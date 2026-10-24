package handler

import (
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gomodule/redigo/redis"
)

// 哨兵拓扑下"主库地址"是动态的: 主从切换后哨兵会给出新的地址。
// 这里缓存的是最近一次问到的地址, 由 dialRedis 在每次建连时复用,
// 只有连不上(或连上发现是只读从库)时才重新向哨兵要地址。
const (
	sentinelTimeout        = 3 * time.Second
	sentinelDialTimeout    = 3 * time.Second
	sentinelCommandTimeout = 2 * time.Second
)

type sentinelRoute struct {
	Addr string
	Time time.Time
}

var (
	sentinelMu    sync.Mutex
	sentinelAddrs = map[string]sentinelRoute{}
)

// dialRedis 建立一条到"逻辑 Redis"的连接。
//
// 单机模式下就是直连 ip:port; 哨兵模式下先问哨兵主库在哪, 连上后再确认
// 这条确实是主库 —— 切换过程中哨兵可能还短暂返回旧地址, 那时连上的从库会
// 拒绝写命令, 用户会看到莫名其妙的 READONLY 报错。
func dialRedis(config connection, dialOpts []redis.DialOption) (redis.Conn, error) {
	if !config.useSentinel() {
		return redis.Dial("tcp", config.Addr(), dialOpts...)
	}
	addr, err := resolveMasterAddr(config)
	if err != nil {
		return nil, err
	}
	conn, err := redis.Dial("tcp", addr, append(dialOpts, redis.DialConnectTimeout(sentinelDialTimeout))...)
	if err != nil {
		// 缓存地址失效(主库被换掉/机器下线): 清掉缓存, 下一轮向哨兵重问
		forgetSentinelRoute(config)
		return nil, fmt.Errorf("主库 %s 连接失败: %s", addr, errText(err))
	}
	return conn, nil
}

// resolveMasterAddr 返回可用的主库地址: 优先用缓存, 缓存失效再问哨兵。
func resolveMasterAddr(config connection) (string, error) {
	key := config.sentinelKey()
	sentinelMu.Lock()
	route, ok := sentinelAddrs[key]
	sentinelMu.Unlock()
	if ok {
		return route.Addr, nil
	}

	addr, err := querySentinelMaster(config)
	if err != nil {
		return "", err
	}
	sentinelMu.Lock()
	sentinelAddrs[key] = sentinelRoute{Addr: addr, Time: time.Now()}
	sentinelMu.Unlock()
	return addr, nil
}

// sentinelKey 缓存主库地址用的键: 同一个拓扑(主库名 + 哨兵列表)共用一份缓存
func (c connection) sentinelKey() string {
	addrs := c.sentinelAddrList()
	sort.Strings(addrs)
	return c.sentinelMasterName() + "@" + strings.Join(addrs, ",")
}

// forgetSentinelRoute 丢弃缓存的主库地址
func forgetSentinelRoute(config connection) {
	sentinelMu.Lock()
	delete(sentinelAddrs, config.sentinelKey())
	sentinelMu.Unlock()
}

// querySentinelMaster 依次问每个哨兵要主库地址, 第一个给出答案的就是了。
// 单个哨兵挂掉不能拖累整体: 这是哨兵存在的意义, 只问第一个等于没做高可用。
func querySentinelMaster(config connection) (string, error) {
	var errs []string
	for _, addr := range config.sentinelAddrList() {
		master, err := askSentinel(addr, config.sentinelMasterName(), config.Username, config.Auth)
		if err == nil {
			return master, nil
		}
		errs = append(errs, fmt.Sprintf("%s: %s", addr, errText(err)))
	}
	if len(errs) == 0 {
		return "", errors.New("未配置哨兵地址")
	}
	return "", fmt.Errorf("所有哨兵都不可用 -> %s", strings.Join(errs, "; "))
}

// askSentinel 向单个哨兵查询主库地址。
//
// 注意哨兵自己的认证和 Redis 的不一定相同, 但 Redis Desktop 的连接配置里只有
// 一组账号密码, 所以这里"配了就带上"。哨兵没开认证时 AUTH 会报错, 忽略即可
// —— 真正要紧的是后面的 SENTINEL 查询能不能过。
func askSentinel(addr, masterName, username, password string) (string, error) {
	conn, err := redis.Dial("tcp", addr,
		redis.DialConnectTimeout(sentinelTimeout),
		redis.DialReadTimeout(sentinelCommandTimeout),
		redis.DialWriteTimeout(sentinelCommandTimeout))
	if err != nil {
		return "", err
	}
	defer conn.Close()

	if password != "" {
		if username != "" {
			_, _ = conn.Do("AUTH", username, password)
		} else {
			_, _ = conn.Do("AUTH", password)
		}
	}

	reply, err := redis.StringMap(conn.Do("SENTINEL", "master", masterName))
	if err != nil {
		return "", fmt.Errorf("查询主库 %q 失败: %s", masterName, errText(err))
	}
	ip, port := reply["ip"], reply["port"]
	if ip == "" || port == "" {
		return "", fmt.Errorf("哨兵未返回主库 %q 的地址", masterName)
	}
	return net.JoinHostPort(ip, port), nil
}

// checkMasterRole 确认连上的确实是主库。
// 版本太老不支持 ROLE, 这时不拦 —— 宁可放过也不要误伤。
func checkMasterRole(conn redis.Conn) error {
	role, err := redis.String(conn.Do("ROLE"))
	if err != nil {
		return nil
	}
	if strings.EqualFold(role, "slave") {
		return errors.New("哨兵返回的地址是只读从库(主从可能正在切换), 稍后重试")
	}
	return nil
}

// safeDial 建连并完成 AUTH / 角色确认等握手动作, 失败时保证连接被关闭。
func safeDial(config connection, dialOpts []redis.DialOption) (redis.Conn, error) {
	conn, err := dialRedis(config, dialOpts)
	if err != nil {
		return nil, err
	}
	if config.useSentinel() {
		if err := checkMasterRole(conn); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	if config.Auth != "" {
		if config.Username != "" {
			_, err = conn.Do("AUTH", config.Username, config.Auth)
		} else {
			_, err = conn.Do("AUTH", config.Auth)
		}
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	return conn, nil
}

// ---------- connection 上的哨兵相关方法 ----------

// useSentinel 该连接是否走哨兵模式
func (c connection) useSentinel() bool {
	return strings.EqualFold(strings.TrimSpace(c.Mode), connectionModeSentinel)
}

// sentinelMasterName 监听的 master 名, 哨兵配置里叫 sentinel monitor <name> ... 的那个
func (c connection) sentinelMasterName() string {
	if v := strings.TrimSpace(c.MasterName); v != "" {
		return v
	}
	return strings.TrimSpace(c.Ip)
}

// sentinelAddrList 规范化后的哨兵地址列表。
// 保留用户的书写顺序(同机房优先), 但不让重复项干扰"第一个能用的就是它"的判断。
func (c connection) sentinelAddrList() []string {
	seen := map[string]struct{}{}
	var out []string
	for _, raw := range strings.Split(strings.ReplaceAll(c.Sentinels, ";", ","), ",") {
		addr := normalizeSentinelAddr(raw)
		if addr == "" {
			continue
		}
		if _, ok := seen[addr]; ok {
			continue
		}
		seen[addr] = struct{}{}
		out = append(out, addr)
	}
	return out
}

// normalizeSentinelAddr 补默认端口并校验可解析性。
// 用户很自然会写成 10.0.0.1(漏端口) 或 redis://host:26379,
// 这两类在保存时就该纠正好, 而不是等到连接时报"连不上"。
func normalizeSentinelAddr(raw string) string {
	addr := strings.TrimSpace(raw)
	if addr == "" {
		return ""
	}
	if i := strings.Index(addr, "://"); i >= 0 {
		addr = addr[i+3:]
	}
	if i := strings.Index(addr, "/"); i >= 0 {
		addr = addr[:i]
	}
	if addr == "" {
		return ""
	}
	host, port, err := net.SplitHostPort(addr)
	if err == nil {
		if port == "" {
			port = defaultSentinelPort
		}
		return net.JoinHostPort(host, port)
	}
	if strings.Contains(err.Error(), "missing port in address") {
		return net.JoinHostPort(addr, defaultSentinelPort)
	}
	// 解析不了的地址原样留下, 让连接时报错而不是静默丢掉一个哨兵
	return addr
}

// sentinelLabel 给用户看的拓扑描述, 用于错误提示和导出文件的来源标注
func (c connection) sentinelLabel() string {
	addrs := c.sentinelAddrList()
	sort.Strings(addrs)
	return fmt.Sprintf("%s@[%s]", c.sentinelMasterName(), strings.Join(addrs, ","))
}

// validate 保存前的基本校验: 参数缺了就直接说清楚, 不要等到建连超时才报一句
// "connection refused"。
func (c connection) validate() error {
	if !c.useSentinel() {
		if strings.TrimSpace(c.Ip) == "" {
			return errors.New("地址不能为空")
		}
		return nil
	}
	if c.sentinelMasterName() == "" {
		return errors.New("哨兵模式需要填写主库名(master name)")
	}
	if len(c.sentinelAddrList()) == 0 {
		return errors.New("哨兵模式需要至少一个哨兵地址")
	}
	for _, addr := range c.sentinelAddrList() {
		if _, _, err := net.SplitHostPort(addr); err != nil {
			return fmt.Errorf("哨兵地址格式不正确: %s", addr)
		}
	}
	return nil
}

// identity 判重用的连接标识。
// 哨兵模式按「主库名 + 哨兵列表」判重, 按 ip:port 判会把名字不同但指向同一
// 拓扑的连接放进去, 用户之后分不清哪个才是有效的。
func (c connection) identity() string {
	if c.useSentinel() {
		addrs := c.sentinelAddrList()
		sort.Strings(addrs)
		return "sentinel|" + c.sentinelMasterName() + "|" + strings.Join(addrs, ",")
	}
	return "standalone|" + strings.ToLower(strings.TrimSpace(c.Ip)) + "|" + strings.TrimSpace(c.Port)
}

// sourceLabel 导出文件里标注数据来源。
// 哨兵模式下写 ip:port 是误导性的 —— 那条地址第二天可能就是从库或已下线。
func (c connection) sourceLabel() string {
	if c.useSentinel() {
		if addr, err := resolveMasterAddr(c); err == nil {
			return c.sentinelLabel() + " -> " + addr
		}
		return c.sentinelLabel()
	}
	return c.Addr()
}
