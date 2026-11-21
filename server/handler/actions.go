package handler

import (
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/xiusin/logger"

	"github.com/gomodule/redigo/redis"
)

var (
	pubSubs   = map[string]bool{}
	pubSubsMu sync.Mutex
)
var cliClients = cliConns{conns: map[string]redis.Conn{}}

type slowLog struct {
	UsedTime string `json:"used_time"`
	Command  string `json:"command"`
	Time     string `json:"time"`
}

type ConnectionListItem struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type cliConns struct {
	sync.Mutex
	conns map[string]redis.Conn
}

var loc, _ = time.LoadLocation("PRC")

func RedisManagerGetInfo(data RequestData) string {
	var (
		d    string
		c    []string
		logs []interface{}
	)
	err := withConn(data, false, func(client redis.Conn) error {
		var err error
		if d, err = redis.String(client.Do("INFO")); err != nil {
			return err
		}
		if c, err = redis.Strings(client.Do("CONFIG", "GET", "*")); err != nil {
			return err
		}
		logs, err = redis.Values(client.Do("SLOWLOG", "GET", 50))
		return err
	})
	ThrowIf(err)

	structLogs := []slowLog{}
	for _, log := range logs {
		var sl slowLog
		for k, val := range log.([]interface{}) {
			if k == 1 {
				sl.Time = time.Unix(val.(int64), 0).In(loc).Format("2006-01-02 15:04:05")
			} else if k == 2 {
				sl.UsedTime = strconv.Itoa(int(val.(int64)))
			} else if k == 3 {
				sl.Command = strings.TrimRight(strings.TrimLeft(fmt.Sprintf("%s", val), "["), "]")
			}
		}
		structLogs = append(structLogs, sl)
	}

	return JSON(ResponseData{SuccessCode, "保存成功", RequestData{"data": d, "config": c, "slowLogs": structLogs}})
}

func RedisManagerConnectionTest(data RequestData) string {
	config := connectionFromRequest(data)
	// 测试连接不看名称: 用户往往是先试通再想起名字
	ThrowIf(config.validate())
	return JSON(ResponseData{SuccessCode, probeConnection(config), nil})
}

// connectionFromRequest 从请求参数里取连接配置。
// 全部走 str() 而不是类型断言: 前端漏传字段时断言会直接 panic,
// 用户只看到一条空白的失败提示。
func connectionFromRequest(data RequestData) connection {
	return connection{
		Ip:         str(data["ip"]),
		Port:       str(data["port"]),
		Username:   str(data["username"]),
		Auth:       str(data["auth"]),
		Mode:       str(data["mode"]),
		Sentinels:  str(data["sentinels"]),
		MasterName: str(data["masterName"]),
	}
}

// probeConnection 真正握一次手: 连不上/密码错/只读从库等情况在保存前就告诉用户,
// 而不是存下一条永远连不上的配置, 之后每次展开都失败
func probeConnection(config connection) string {
	target := config.Addr()
	if config.useSentinel() {
		target = config.sentinelLabel()
	}
	// 哨兵模式下 dialRedis 会先问哨兵要主库地址, 再确认连上的是主库
	client, err := dialRedis(config, []redis.DialOption{
		redis.DialConnectTimeout(5 * time.Second),
		redis.DialReadTimeout(5 * time.Second),
		redis.DialWriteTimeout(5 * time.Second),
	})
	ThrowIf(err, "无法连接到 "+target+": "+errText(err))
	defer client.Close()

	// 先看服务端要不要密码: 配了密码但没传 → 直接提示; 没配密码却传了 → 也不必 AUTH
	needAuth := false
	if reply, err := redis.Strings(client.Do("CONFIG", "GET", "requirepass")); err == nil && len(reply) > 1 {
		needAuth = reply[1] != ""
	} else if err != nil {
		// 部分托管 Redis 禁用了 CONFIG, 退回 NOAUTH 探测
		_, pingErr := client.Do("PING")
		needAuth = pingErr != nil && strings.Contains(strings.ToLower(pingErr.Error()), "noauth")
	}
	if config.Auth == "" && needAuth {
		ThrowIf(true, "该 Redis 需要密码认证, 请填写密码")
	}
	if config.Auth != "" {
		var err error
		if config.Username != "" {
			_, err = client.Do("AUTH", config.Username, config.Auth)
		} else {
			_, err = client.Do("AUTH", config.Auth)
		}
		if err != nil {
			ThrowIf(true, "密码认证失败: "+errText(err))
		}
	}

	_, err = client.Do("PING")
	ThrowIf(err, "连接不可用: "+errText(err))
	if config.useSentinel() {
		// 主从尚未切换完成时哨兵可能仍指向旧地址, 提示里带出实际连到的主库
		addr, _ := resolveMasterAddr(config)
		return "连接成功（哨兵 " + config.sentinelLabel() + " → 主库 " + addr + "）"
	}
	return "连接成功"
}

func RedisManagerConfigSave(data RequestData) string {
	config := connectionFromRequest(data)
	config.Title = str(data["title"])
	config.Readonly, _ = strconv.ParseBool(str(data["readonly"]))
	totalConnection = totalConnection + 1
	config.ID = int64(totalConnection)
	ThrowIf(config.Title == "", "名称不能为空")
	ThrowIf(config.validate())

	// 保存前先握一次手: 密码错/端口不通的配置不应该被存下来。
	// 这一步要放在判重之前 —— 否则用户改了密码再保存, 只会看到"已存在相同连接",
	// 完全不知道真正的原因是密码错了。
	probeConnection(config)
	for _, conn := range connectionList {
		if conn.identity() == config.identity() {
			return JSON(ResponseData{FailedCode, "已经存在相同的连接, 名称为: " + conn.Title, nil})
		}
	}
	connectionList = append(connectionList, config)
	ThrowIf(writeConfigJSON())
	return JSON(ResponseData{SuccessCode, "保存成功", config})
}

func RedisManagerConnectionList(_ RequestData) string {
	ThrowIf(readConfigJSON())
	var conns = []ConnectionListItem{}
	for _, conn := range connectionList {
		conns = append(conns, ConnectionListItem{ID: conn.ID, Title: conn.Title})
	}
	return JSON(ResponseData{SuccessCode, "获取列表成功", conns})
}

// str 安全取字符串参数: 前端偶尔会漏传字段, 直接断言会 panic
func str(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}

// zsetScore zset 的分值: 新前端放 score, 老前端放 rowkey, 两个都认
func zsetScore(data RequestData) interface{} {
	if v, ok := data["score"]; ok && toString(v) != "" {
		return v
	}
	return data["rowkey"]
}

// rowField hash 删除时优先用 rowkey 指定的字段, 兼容老前端只传 data 的形式
func rowField(data RequestData) string {
	if v, ok := data["rowkey"].(string); ok && v != "" {
		return v
	}
	return toString(data["data"])
}

// scoreOf 分值必须原样透传: 之前走 getFromInterfaceOrFloat64ToInt 会把 1.5 截成 1,
// 用户填小数分值, 落库后变成整数, 数据被悄悄改坏
func scoreOf(v interface{}) interface{} {
	switch val := v.(type) {
	case nil:
		return "0"
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case int:
		return strconv.Itoa(val)
	case string:
		if val == "" {
			return "0"
		}
		return val
	}
	return fmt.Sprint(v)
}

// getFromInterfaceOrFloat64ToInt 把可选参数转成整数。
// 参数缺失(nil) 时返回 0 而不是 panic: 很多接口的 index/todb 是可选的,
// 调用方拿不到参数就整条请求失败, 用户只会看到"invalid type: <nil>"。
func getFromInterfaceOrFloat64ToInt(id interface{}) int {
	switch v := id.(type) {
	case nil:
		return 0
	case float64:
		return int(v)
	case float32:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(v))
		return n
	case []byte:
		n, _ := strconv.Atoi(strings.TrimSpace(string(v)))
		return n
	default:
		return 0
	}
}

func RedisManagerRenameKey(data RequestData) string {
	newKey := str(data["newKey"])
	ThrowIf(len(newKey) == 0, "new key is empty")

	err := withConn(data, true, func(client redis.Conn) error {
		key := requiredKey(data)
		exists, err := redis.Int64(client.Do("EXISTS", newKey))
		if err != nil {
			return err
		}
		if exists != 0 {
			return errors.New("新名称已存在")
		}
		_, err = client.Do("RENAME", key, newKey)
		return err
	})
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "重命名成功", nil})
}

func RedisManagerMoveKey(data RequestData) string {
	// MOVE 之后 key 已经换了库, 连接级错误重试是幂等的(MOVE 不存在会返回 0),
	// 可以放心走 withConn
	err := withConn(data, true, func(client redis.Conn) error {
		key := requiredKey(data)
		_, err := client.Do("MOVE", key, str(data["todb"]))
		return err
	})
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "移动成功", nil})
}

// RedisPubSubGuarded 在只读模式等前置校验之后执行发布订阅。
// guard 返回非空字符串表示被拒绝, 此时直接把原因回给调用方。
func RedisPubSubGuarded(data RequestData, guard func() string) string {
	if guard != nil {
		if msg := guard(); msg != "" {
			return msg
		}
	}
	return RedisPubSub(data)
}

func RedisPubSub(data RequestData) string {
	wsIntf := data["ws"]
	channelPrefix := "channel-"
	var ws *websocket.Conn
	if wsIntf != nil {
		channelPrefix = "ws-channel-"
		ws = wsIntf.(*websocket.Conn)
	} else {
		ws = nil
	}
	cfg, err := GetServerCfg(data)
	ThrowIf(err)
	client, _ := getRedisClient(data, false, false)
	defer client.Close()
	id := getFromInterfaceOrFloat64ToInt(data["id"])
	channels, err := redis.Strings(client.Do("PUBSUB", "channels"))
	ThrowIf(err)

	// 检查订阅所有通道
	if ws != nil {
		key := fmt.Sprintf("%s%d", channelPrefix, id)
		// 每条 websocket 都订阅自己的一份, 用连接地址区分不同的订阅者。
		// 不能按连接 id 做全局去重: 旧 socket 关闭后订阅协程要等下次写入失败才退出,
		// 这段窗口内新 socket 会被告知"已订阅", 结果一条消息都收不到。
		subKey := key + "@" + ws.RemoteAddr().String()
		pubSubsMu.Lock()
		_, subscribed := pubSubs[subKey]
		pubSubs[subKey] = true
		pubSubsMu.Unlock()

		if !subscribed {
			go func() {
				// 退出时清掉标记, 否则这条 websocket 关掉后重新连上永远订阅不了:
				// 标记还在, 就再也不会进入这个分支
				defer func() {
					pubSubsMu.Lock()
					delete(pubSubs, subKey)
					pubSubsMu.Unlock()
					if err := recover(); err != nil {
						logger.Warningf("pubsub goroutine exit: %v", err)
					}
				}()
				// 订阅用自己的连接: 传进来的 client 会被 handler 稍后 Close,
				// 复用同一条连接会让订阅协程随时读到 "use of closed connection"。
				// 哨兵模式下同样要问哨兵要主库地址, 否则切换后订阅会静默断掉。
				subConn, err := safeDial(cfg, []redis.DialOption{
					redis.DialConnectTimeout(5 * time.Second),
				})
				if err != nil {
					logger.Warning("pubsub dial failed: ", err)
					return
				}
				defer subConn.Close()
				pubsub := redis.PubSubConn{Conn: subConn}
				if err := pubsub.PSubscribe("*"); err != nil {
					logger.Warning("psubscribe failed: ", err)
					return
				}
				for {
					// 必须走 PubSubConn.Receive: 它会把原始帧解析成 redis.Message/redis.Subscription。
					// 直接用 Conn.Receive 拿到的是 []interface{}, 类型断言永远不成立, 消息被静默丢弃。
					message := pubsub.Receive()
					switch v := message.(type) {
					case redis.Message:
						retData := map[string]string{
							"data":    string(v.Data),
							"id":      strconv.Itoa(id),
							"channel": v.Channel,
							"time":    time.Now().In(loc).Format("15:04:05"),
						}
						resultValue, _ := json.Marshal(&retData)
						_ = ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
						if wErr := ws.WriteMessage(websocket.TextMessage, resultValue); wErr != nil {
							// 对端已断开: 退出, 由前端重连后重新订阅
							logger.Warningf("pubsub write to ws failed, stop: %v", wErr)
							_ = ws.Close()
							return
						}
					case redis.Subscription:
						// 订阅/退订确认帧, 忽略
					case error:
						if v != io.EOF {
							logger.Warning("pubsub server error: ", v)
						}
						return
					}
				}
			}()
		}
	}

	// 获取所有通道列表, 如果通道还没订阅那么就开启订阅协程
	if channel, ok := data["channel"]; ok {
		msg := data["msg"]
		ThrowIf(msg == "" || channel == "", "发布内容失败")
		var flag bool // 先查看是否有消费者订阅频道
		for _, ch := range channels {
			if ch == channel {
				flag = true
				break
			}
		}
		if !flag {
			go func() {
				client, _ := getRedisClient(data, false, false)
				defer client.Close()
				pubsub := redis.PubSubConn{Conn: client}
				if err := pubsub.Subscribe(channel); err != nil {
					panic(err)
				}
				for range time.Tick(time.Second * 10) {
					pubsub.ReceiveWithTimeout(time.Second)
				}
			}()
		}
		_, err := client.Do("PUBLISH", channel, msg)
		ThrowIf(err)
		return JSON(ResponseData{SuccessCode, "发布内容成功", nil})
	}

	return JSON(ResponseData{SuccessCode, SuccessMsg, channels})
}

func RedisManagerCommand(data RequestData) string {
	cliClients.Lock()
	defer cliClients.Unlock()
	id := strconv.Itoa(getFromInterfaceOrFloat64ToInt(data["id"]))
	conn, ok := cliClients.conns[id]
	if !ok || conn == nil || conn.Err() != nil {
		// 上一条命令超时会让连接进入脏状态, 这里顺手丢掉重建,
		// 否则 CLI 之后每条命令都会拿到 "use of closed connection"
		if conn != nil {
			_ = conn.Close()
		}
		conn, _ = getRedisClient(data, false, false)
		cliClients.conns[id] = conn
	}
	command, ok := data["command"]
	ThrowIf(!ok, "command empty!")

	cmdName, args, err := parseCommandPayload(command)
	if err != nil {
		return JSON(ResponseData{SuccessCode, SuccessMsg, "(error) " + err.Error()})
	}
	val, err := conn.Do(cmdName, args...)
	if err != nil && isConnLevelError(err) {
		// 连接级错误(主从切换、连接被踢、超时)只丢连接重连重试一次。
		// 不重试的话, 哨兵刚完成切换的那几秒里, CLI 会把 "connection refused"
		// 直接抛给用户, 而下一条命令又莫名其妙好了 —— 看起来像服务端抽风。
		// 重试前先丢掉旧连接(也就丢掉了缓存的主库地址), 让哨兵重新指路。
		_ = conn.Close()
		delete(cliClients.conns, id)
		dropRedisPool(data)
		conn, _ = getRedisClient(data, false, false)
		cliClients.conns[id] = conn
		val, err = conn.Do(cmdName, args...)
	}
	if err != nil {
		return JSON(ResponseData{SuccessCode, SuccessMsg, fmt.Sprintf("(error) %s", err)})
	}
	return JSON(ResponseData{SuccessCode, SuccessMsg, formatReply(val)})
}

// parseCommandPayload 解析前端提交的命令。
//
// 新前端提交 JSON 参数数组; 老前端提交的是整行命令字符串。两种都认,
// 字符串一律走 parseCLIArgs, 不再用 strings.Split(str, " ") ——
// 那样 SET key "a b" 会被拆散, 中文输入法打出来的全角空格也取不到参数。
func parseCommandPayload(command interface{}) (string, []interface{}, error) {
	switch raw := command.(type) {
	case []interface{}:
		if len(raw) == 0 {
			return "", nil, errors.New("命令不能为空")
		}
		name := str(raw[0])
		if name == "" {
			return "", nil, errors.New("命令不能为空")
		}
		args := make([]interface{}, 0, len(raw)-1)
		for _, v := range raw[1:] {
			args = append(args, fmt.Sprintf("%v", v))
		}
		return name, args, nil
	default:
		args, complete := parseCLIArgs(decodeCommandArg(command))
		if !complete {
			return "", nil, errors.New("命令中引号未闭合")
		}
		if len(args) == 0 {
			return "", nil, errors.New("命令不能为空")
		}
		return args[0], toInterfaces(args[1:]), nil
	}
}

// formatReply 把 redigo 的返回值渲染成 redis-cli 风格的文本
func formatReply(val interface{}) string {
	if val == nil {
		return "(nil)"
	}
	switch val := val.(type) {
	case []byte, string:
		res, _ := redis.String(val, nil)
		return res
	case int64, int, int32:
		res, _ := redis.Int64(val, nil)
		return fmt.Sprintf("(integer) %d", res)
	case []interface{}:
		var ret = ""
		parseInterfaces(val, &ret)
		return ret
	default:
		return fmt.Sprintf("%v", val)
	}
}

func parseInterfaces(val []interface{}, target *string) {
	var strs = []string{}
	if len(val) == 0 {
		*target = "(empty list or set)"
		return
	}
	var i int
	strList, err := redis.ByteSlices(val, nil)
	if err == nil {
		for _, v := range strList {
			i++
			strs = append(strs, fmt.Sprintf("%d) \"%s\"", i, string(v)))
		}
		*target = strings.Join(strs, "<br/>")
		return
	}
	res, err := redis.StringMap(val, nil)
	if err == nil {
		for k, v := range res {
			i++
			if ok, _ := regexp.MatchString("^d+$", k); ok {
				strs = append(strs, strconv.Itoa(i)+") "+k)
			} else {
				strs = append(strs, strconv.Itoa(i)+`) "`+k+`"`)
			}
			i++
			strs = append(strs, strconv.Itoa(i)+") \""+v+"\"")
		}
		*target = strings.Join(strs, "<br/>")
		return
	}
	deepLoopInterfaces(val, &strs, 0, "")
	*target = strings.Join(strs, "<br/>")
}

func deepLoopInterfaces(val []interface{}, strs *[]string, level int, prefix string) {
	if level == 10 {
		return
	}
	for k, v := range val {
		item := ""
		if k == 0 && prefix != "" {
			item += prefix
		}
		item += strings.Repeat("　", level)
		switch v := v.(type) {
		case []byte:
			*strs = append(*strs, fmt.Sprintf("%s%d)　%s", item, k+1, string(v)))
		case string:
			*strs = append(*strs, fmt.Sprintf("%s%d)　%s", item, k+1, v))
		case int, int8, int32, int64:
			*strs = append(*strs, fmt.Sprintf("%s%d)　%d", item, k+1, v))
		case []interface{}:
			exp, _ := regexp.Compile("　+")
			item = exp.ReplaceAllString(item, "　")
			deepLoopInterfaces(v, strs, level+1, fmt.Sprintf("%s%d)　", item, k+1))
		default:
			*strs = append(*strs, fmt.Sprintf("%s,%+v", reflect.TypeOf(v), v))
		}
	}
}

func RedisManagerRemoveConnection(data RequestData) string {
	var configs []connection
	id := int64(getFromInterfaceOrFloat64ToInt(data["id"]))
	if id == 0 {
		return JSON(ResponseData{SuccessCode, FailedMsg, nil})
	}
	for _, v := range connectionList {
		if v.ID != id {
			configs = append(configs, v)
		}
	}
	// 先把运行时对象关掉再摘配置: dropRedisPool 需要从 connectionList 找到配置,
	// 它会关闭连接池并清掉哨兵主库地址缓存。
	dropRedisPool(data)
	// CLI 是长连接, 不主动关会一直占着这个连接的 socket
	cliClients.Lock()
	cliID := strconv.Itoa(int(id))
	if conn, ok := cliClients.conns[cliID]; ok {
		_ = conn.Close()
		delete(cliClients.conns, cliID)
	}
	cliClients.Unlock()
	connectionList = configs
	_ = writeConfigJSON()
	return JSON(ResponseData{SuccessCode, SuccessMsg, nil})
}

var redisPools = map[int64]*redis.Pool{}
var redisPoolsMu sync.Mutex

// dropRedisPool 关闭并移除某个连接的池子。
// 主要用在重试路径上: 池子的 Dial 闭包捕获了建池时的连接配置,
// 拓扑变了(哨兵切主)之后必须重建, 否则重试还是往旧地址拨。
func dropRedisPool(data RequestData) {
	// GetServerCfg 找不到连接时是抛 panic 而不是返回 error, 这里必须挡住:
	// 重试路径不该因为"连接已被删掉"而把整条请求搞崩
	var config connection
	if guarded := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("recovered: %v", r)
			}
		}()
		config, err = GetServerCfg(data)
		return err
	}; guarded() != nil {
		return
	}
	redisPoolsMu.Lock()
	pool, ok := redisPools[config.ID]
	delete(redisPools, config.ID)
	redisPoolsMu.Unlock()
	if ok && pool != nil {
		_ = pool.Close()
	}
	if config.useSentinel() {
		// 池子没了, 主库地址缓存也一并丢掉, 让下一次建连重新问哨兵
		forgetSentinelRoute(config)
	}
}

func GetServerCfg(data RequestData) (connection, error) {
	var config = connection{}
	if len(connectionList) == 0 {
		_ = readConfigJSON()
	}
	id := getFromInterfaceOrFloat64ToInt(data["id"])
	config.ID = int64(id)
	for _, v := range connectionList {
		if v.ID == config.ID {
			config = v
			break
		}
	}
	ThrowIf(config.Title == "", "no connection")
	return config, nil
}

func getRedisClient(data RequestData, getSelectedIndexClient bool, getKey bool) (redis.Conn, string) {
	var pool *redis.Pool
	var ok bool
	config, err := GetServerCfg(data)
	ThrowIf(err)

	// redisPools 是全局 map, 同一连接的 flags/dblist/监控采样会并发进来;
	// 不加锁直接写会触发 Go 运行时的 concurrent map writes 直接崩进程。
	redisPoolsMu.Lock()
	if pool, ok = redisPools[config.ID]; !ok {
		pool = &redis.Pool{
			Dial: func() (conn redis.Conn, err error) {
				// 建连失败必须返回 error: 用 ThrowIf 抛 panic 会被池子当成"建连成功但连接为空",
				// 后续每次取连接都拿到坏连接, 节点就一直卡在 loading
				//
				// dialRedis 内部处理了单机/哨兵的差别: 哨兵模式下每次建连都拿缓存的主库地址,
				// 连不上就重新问哨兵 —— 主从切换后不需要重启服务
				conn, err = safeDial(config, []redis.DialOption{
					redis.DialConnectTimeout(dialConnectTimeout),
					// 读超时按慢命令留余量(KEEYS/SORT/大 SCAN 都可能很慢),
					// 单次超时由 withConn 丢弃并重建连接, 不再当成"服务器断了"
					redis.DialReadTimeout(commandReadTimeout),
					redis.DialWriteTimeout(dialWriteTimeout),
				})
				if err != nil {
					return nil, err
				}
				_, _ = conn.Do("CLIENT", "SETNAME", fmt.Sprintf("RDM:(%d):CLIENT(%d)", config.ID, rand.Intn(19999)))
				return conn, nil
			},
			TestOnBorrow: func(c redis.Conn, t time.Time) error {
				// 两层检查缺一不可:
				//   1. Err() != nil 说明这条连接已经出过错(超时/协议错), 再复用只会报
				//      "use of closed network connection";
				//   2. Err() 为 nil 不代表可用 —— 服务端踢掉连接后客户端要等下次读写才发现,
				//      所以还要 PING 一次探活。
				// 之前只在空闲超过 3 分钟时才 PING, 一次慢命令就能让后续每条命令都失败。
				if isBrokenConn(c) {
					return errBadConn
				}
				if _, err := c.Do("PING"); err != nil {
					return err
				}
				return nil
			},
			MaxIdle: 3, MaxActive: 0, IdleTimeout: time.Minute * 10, Wait: true,
		}
		// 哨兵模式不缓存连接: 池里的空闲连接指向的是"上一次的主库",
		// 主从切换之后它们还在, 借出来照样能用但写不进去(READONLY)。
		// 每次现连虽然多一次握手, 换来的是写操作一定落在当前主库上。
		if config.useSentinel() {
			pool.MaxIdle = 0
			pool.IdleTimeout = time.Second
		}
		redisPools[config.ID] = pool
	}
	redisPoolsMu.Unlock()
	client := pool.Get()
	var index = 0
	if getSelectedIndexClient {
		index = getFromInterfaceOrFloat64ToInt(data["index"])
	}
	_, _ = client.Do("SELECT", index)
	var key string
	if getKey {
		key = data["key"].(string)
		ThrowIf(key == "", "please select the key to operate")
	} else {
		key = ""
	}
	return client, key
}

// contentPageSize 内容分页大小, 与前端分页器保持一致
const contentPageSize = 50

func contentPage(data RequestData) int {
	page := 1
	if v, ok := data["current"]; ok {
		if n := getFromInterfaceOrFloat64ToInt(v); n > 0 {
			page = n
		}
	}
	return page
}

// keyPageSize 单次拉取的 key 数量
func keyPageSize(data RequestData) int {
	size := 3000
	if v, ok := data["size"]; ok {
		if n := getFromInterfaceOrFloat64ToInt(v); n > 0 {
			size = n
		}
	}
	return size
}

// endIndex 计算 LRANGE 的结束下标, 超出范围时用 -1 表示末尾
func endIndex(offset, size int, total int64) int {
	end := offset + size - 1
	if int64(end) >= total {
		return -1
	}
	return end
}

// contentMatcher 集合内容的检索器。
// 检索在服务端做: 先把命中的元素下标算出来, 再按下标切片返回。
// 之所以不直接回传"这一页的匹配结果", 是为了让前端的分页总数、页码与真实数据一致
// —— 之前是只过滤当前页, 翻页和搜索互相打架。
type contentMatcher struct {
	keyword string
}

func newContentMatcher(data RequestData) *contentMatcher {
	if v, ok := data["search"].(string); ok {
		return &contentMatcher{keyword: strings.ToLower(strings.TrimSpace(v))}
	}
	return &contentMatcher{}
}

func (m *contentMatcher) active() bool {
	return m.keyword != ""
}

// contains 支持一行里有多个 token 时用空格分隔, 同时命中才算匹配
func (m *contentMatcher) contains(texts ...interface{}) bool {
	if !m.active() {
		return true
	}
	var joined string
	for _, t := range texts {
		joined += strings.ToLower(toString(t)) + " "
	}
	for _, token := range strings.Fields(m.keyword) {
		if !strings.Contains(joined, token) {
			return false
		}
	}
	return true
}

func toString(v interface{}) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case []byte:
		return string(val)
	}
	return fmt.Sprint(v)
}

// paginate 按下标切片, 返回本页数据与命中总数
func paginate(total, page, size int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * size
	filtered := total
	pages := 1
	if filtered > 0 {
		pages = (filtered + size - 1) / size
	}
	if page > pages {
		page = pages
		offset = (page - 1) * size
	}
	end := offset + size
	if end > filtered {
		end = filtered
	}
	if offset > filtered {
		offset = filtered
	}
	return offset, end, filtered
}

// sliceStrings 取 [offset, end) 这段扁平字符串
func sliceStrings(values []string, offset, end int) []string {
	if offset >= len(values) {
		return nil
	}
	if end > len(values) {
		end = len(values)
	}
	return values[offset:end]
}

// shrinkPage 命中数变少后当前页可能已经越界, 回落到最后一页, 避免用户看到空白表格
func shrinkPage(page, size, total int) int {
	if page < 1 {
		return 1
	}
	if total <= 0 || page == 1 {
		return page
	}
	last := (total + size - 1) / size
	if page > last {
		return last
	}
	return page
}

// getKeyValue 按类型读取一页数据, 分页与检索都在服务端完成: 大 list/hash/zset 不再整包回传
func getKeyValue(client redis.Conn, typeStr, key string, ttl int64, page, size int, match *contentMatcher, data RequestData) RequestData {
	if page < 1 {
		page = 1
	}
	// 不带检索时直接用命令自带的偏移, 不用把整个 key 拉回来过一遍
	direct := match == nil || !match.active()
	meta := func(total int) RequestData {
		// 检索命中数变少后页码可能越界, 回落到最后一页, 别让用户看到空白表格
		return RequestData{"type": typeStr, "ttl": ttl, "count": total, "size": size, "current": shrinkPage(page, size, total)}
	}
	// 带检索时按实际切片位置反推页码: 命中数变少会让请求页越界, 回落后要如实告诉前端
	searchMeta := func(total, offset int) RequestData {
		ret := meta(total)
		if total > 0 && offset > 0 {
			ret["current"] = offset/size + 1
		}
		return ret
	}
	switch typeStr {
	case "string":
		// string 不参与检索, 编辑器里直接改就行
		val, err := redis.String(client.Do("GET", key))
		ThrowIf(err)
		return RequestData{"type": typeStr, "data": val, "ttl": ttl, "size": size, "current": 1}
	case "list":
		total, _ := redis.Int64(client.Do("LLEN", key))
		totalI := int(total)
		if direct {
			offset := pageOffset(page, size, totalI)
			val, err := redis.Strings(client.Do("LRANGE", key, offset, endIndex(offset, size, total)))
			ThrowIf(err)
			ret := meta(totalI)
			ret["data"] = val
			return ret
		}
		vals, err := redis.Strings(client.Do("LRANGE", key, 0, -1))
		ThrowIf(err)
		hits := make([]string, 0, len(vals))
		for _, v := range vals {
			if match.contains(v) {
				hits = append(hits, v)
			}
		}
		offset, end, count := paginate(len(hits), page, size)
		ret := searchMeta(count, offset)
		ret["data"] = sliceStrings(hits, offset, end)
		return ret
	case "hash":
		total, _ := redis.Int64(client.Do("HLEN", key))
		totalI := int(total)
		var flat []string
		var err error
		if direct {
			sp, err := scanPairs(client, "HSCAN", key, anchorOf(data, key), size)
			ThrowIf(err)
			ret := meta(totalI)
			ret["data"] = sp.values
			ret["anchor"] = sp.anchor
			ret["last"] = sp.last
			return ret
		}
		sp, err := scanPairs(client, "HSCAN", key, "", maxInt(totalI, size))
		ThrowIf(err)
		flat = sp.values
		hits := make([]string, 0, len(flat))
		for i := 0; i+1 < len(flat); i += 2 {
			if match.contains(flat[i], flat[i+1]) {
				hits = append(hits, flat[i], flat[i+1])
			}
		}
		offset, end, count := paginate(len(hits)/2, page, size)
		ret := searchMeta(count, offset)
		ret["data"] = sliceStrings(hits, offset*2, end*2)
		return ret
	case "set":
		total, _ := redis.Int64(client.Do("SCARD", key))
		totalI := int(total)
		var vals []string
		var err error
		if direct {
			sp, err := scanValues(client, "SSCAN", key, anchorOf(data, key), size)
			ThrowIf(err)
			ret := meta(totalI)
			ret["data"] = sp.values
			ret["anchor"] = sp.anchor
			ret["last"] = sp.last
			return ret
		}
		sp, err := scanValues(client, "SSCAN", key, "", maxInt(totalI, size))
		ThrowIf(err)
		vals = sp.values
		hits := make([]string, 0, len(vals))
		for _, v := range vals {
			if match.contains(v) {
				hits = append(hits, v)
			}
		}
		offset, end, count := paginate(len(hits), page, size)
		ret := searchMeta(count, offset)
		ret["data"] = sliceStrings(hits, offset, end)
		return ret
	case "zset":
		total, _ := redis.Int64(client.Do("ZCARD", key))
		totalI := int(total)
		var flat []string
		var err error
		if direct {
			sp, err := scanPairs(client, "ZSCAN", key, anchorOf(data, key), size)
			ThrowIf(err)
			ret := meta(totalI)
			ret["data"] = zsetPairs(sp.values)
			ret["anchor"] = sp.anchor
			ret["last"] = sp.last
			return ret
		}
		sp, err := scanPairs(client, "ZSCAN", key, "", maxInt(totalI, size))
		ThrowIf(err)
		flat = sp.values
		pairs := zsetPairs(flat)
		hits := make([]map[string]string, 0, len(pairs))
		for _, p := range pairs {
			if match.contains(p["value"], p["score"]) {
				hits = append(hits, p)
			}
		}
		offset, end, count := paginate(len(hits), page, size)
		ret := searchMeta(count, offset)
		ret["data"] = hits[offset:end]
		return ret
	case "stream":
		total, _ := redis.Int64(client.Do("XLEN", key))
		totalI := int(total)
		if direct {
			// XRANGE 只能从头往后取, 取到本页末尾后再按页切片
			offset := pageOffset(page, size, totalI)
			val, err := client.Do("XRANGE", key, "-", "+", "COUNT", offset+size)
			ThrowIf(err)
			return buildStreamPage(val, ttl, offset, size, page, totalI)
		}
		val, err := client.Do("XRANGE", key, "-", "+")
		ThrowIf(err)
		items, _ := val.([]interface{})
		hits := make([]interface{}, 0, len(items))
		for _, v := range items {
			if streamMatches(v, match) {
				hits = append(hits, v)
			}
		}
		offset, end, count := paginate(len(hits), page, size)
		if offset >= len(hits) {
			items = nil
		} else {
			items = hits[offset:end]
		}
		return buildStreamPage(items, ttl, 0, len(items), shrinkPage(page, size, count), count)
	}
	ThrowIf(true, "不支持的key类型: "+typeStr)
	return nil
}

// zsetPairs ZSCAN 返回扁平数组 [member, score, ...], 奇数位是分值
func zsetPairs(flat []string) []map[string]string {
	ret := make([]map[string]string, 0, len(flat)/2)
	for i := 0; i+1 < len(flat); i += 2 {
		ret = append(ret, map[string]string{"value": flat[i], "score": flat[i+1]})
	}
	return ret
}

// streamMatches 命中 ID 或任一字段/值即视为匹配
func streamMatches(item interface{}, match *contentMatcher) bool {
	pair, ok := item.([]interface{})
	if !ok || len(pair) < 2 {
		return false
	}
	texts := []interface{}{toString(pair[0])}
	if fields, ok := pair[1].([]interface{}); ok {
		for _, f := range fields {
			texts = append(texts, toString(f))
		}
	}
	return match.contains(texts...)
}

// buildStreamPage 把 XRANGE 原始结果整形成 [{ id: [field, value, ...] }]
func buildStreamPage(val interface{}, ttl int64, offset, end, page, total int) RequestData {
	var retData []map[string][]string
	if vds, ok := val.([]interface{}); ok {
		if offset > 0 {
			if offset >= len(vds) {
				vds = nil
			} else if end < len(vds) {
				vds = vds[offset:end]
			} else {
				vds = vds[offset:]
			}
		}
		for _, v := range vds {
			pair, ok := v.([]interface{})
			if !ok || len(pair) < 2 {
				continue
			}
			item := map[string][]string{}
			xid := toString(pair[0])
			item[xid] = []string{}
			if fv, ok := pair[1].([]interface{}); ok {
				for _, f := range fv {
					item[xid] = append(item[xid], toString(f))
				}
			}
			retData = append(retData, item)
		}
	}
	return RequestData{"type": "stream", "ttl": ttl, "count": total, "size": 50, "current": page, "data": retData}
}

// anchorOf 取上一页返回的锚点, 没有就是第一页
func anchorOf(data RequestData, key string) string {
	// 锚点只对同一个 key 有效, 换 key 时不能沿用
	if v, ok := data["anchor"].(string); ok && data["anchorKey"] == key {
		return v
	}
	return ""
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// pageOffset 计算第 page 页在集合里的起始下标
func pageOffset(page, size, total int) int {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * size
	if offset > total {
		offset = total
	}
	return offset
}

// scanOnce 执行一次 SCAN 族命令, 返回游标与扁平结果
func scanOnce(client redis.Conn, cmd, key, cursor string, count int, pattern ...string) (string, []string, error) {
	args := []interface{}{key, cursor}
	if len(pattern) > 0 && pattern[0] != "" {
		args = append(args, "MATCH", pattern[0])
	}
	args = append(args, "COUNT", count)
	repl, err := client.Do(cmd, args...)
	if err != nil {
		return "0", nil, err
	}
	items, ok := repl.([]interface{})
	if !ok || len(items) != 2 {
		return "0", nil, errors.New("无法解析SCAN返回值")
	}
	next, err := redis.String(items[0], nil)
	if err != nil {
		return "0", nil, err
	}
	values, err := redis.Strings(items[1], nil)
	return next, values, err
}

// scanPage 执行一次 SCAN 族的"定位"扫描: 拿一个目标元素, 用它作为下一页的起点。
// SCAN 族每轮随机返回一部分元素, 用累计"跳过 N 个"来翻页是错的 ——
// 两次调用的游标位置不同, 结果集本身就是随机的, 第 2 页会随机重复/漏掉第 1 页的内容。
// 真正的分页靠锚点: 本页最后一个元素就是下一页的起点。
type scanPage struct {
	values []string // 扁平结果: hash/zset 为 [field, value, ...], set 为 [value, ...]
	anchor string   // 本页最后一个元素的 field/member
	last   bool     // 是否已扫到集合末尾
}

// countStep 一个元素在扁平结果里占几格
func countStep(pairs bool) int {
	if pairs {
		return 2
	}
	return 1
}

// pairsMode hash / zset 的 SCAN 返回扁平 [field, value, ...]
func pairsMode(cmd string) bool {
	return cmd == "HSCAN" || cmd == "ZSCAN"
}

// scanAnchored 从 fromAnchor 开始扫, 取 size 个元素(对 hash/zset 是 size 对)。
//
// 这里踩过几个坑, 记下来免得再犯:
//  1. 不能用"跳过前 N 个"翻页 —— SCAN 族的结果是无序随机的, 两次调用看到的集合不一样,
//     第 2 页会随机重复/漏掉第 1 页的内容;
//  2. "游标归零 = 扫完了"也不成立 —— 小集合单轮就返回全部元素且 cursor=0,
//     大集合则会先返回一批桶和 cursor=0;
//  3. 所以锚点必须在"元素列表"层面定位, 不能依赖游标:
//     先把锚点所在的那一轮 MATCH 出来, 从锚点在结果里的位置往后切。
func scanAnchored(client redis.Conn, cmd, key, fromAnchor string, size, batch int) (scanPage, error) {
	if batch < size {
		batch = size
	}
	if batch <= 0 {
		batch = 50
	}
	pairs := pairsMode(cmd)
	step := countStep(pairs)

	var picked []string
	take := func(values []string, from int) bool {
		for i := from; i+step-1 < len(values); i += step {
			picked = append(picked, values[i:i+step]...)
			if len(picked)/step >= size {
				return true
			}
		}
		return false
	}

	if fromAnchor != "" {
		values, err := scanAll(client, cmd, key)
		if err != nil {
			return scanPage{}, err
		}
		hit := -1
		for i := 0; i+step-1 < len(values); i += step {
			if values[i] == fromAnchor {
				hit = i
				break
			}
		}
		if hit < 0 {
			// 锚点被删了: 退化成从头取, 别返回空列表
			if take(values, 0) {
				return scanPage{values: picked, anchor: picked[len(picked)-step]}, nil
			}
			return scanPage{values: picked, last: true}, nil
		}
		if take(values, hit+step) {
			return scanPage{values: picked, anchor: picked[len(picked)-step]}, nil
		}
		return scanPage{values: picked, anchor: anchorOfPicked(picked, fromAnchor, step), last: true}, nil
	}

	cursor := "0"
	for {
		next, values, err := scanOnce(client, cmd, key, cursor, batch)
		if err != nil {
			return scanPage{}, err
		}
		if pairs && len(values)%2 != 0 {
			// 单元素的哈希不会出现半对, 真要出现就丢掉尾部, 别让 field/value 错位
			values = values[:len(values)-1]
		}
		if take(values, 0) {
			return scanPage{values: picked, anchor: picked[len(picked)-step]}, nil
		}
		if next == "0" {
			return scanPage{values: picked, anchor: anchorOfPicked(picked, fromAnchor, step), last: true}, nil
		}
		cursor = next
	}
}

// scanAll 把整个集合的扁平结果扫完。
// 只在"从锚点续扫"时用: SCAN 族没有稳定的偏移语义, 要保证第 N 页不重复不遗漏,
// 只能以完整结果为基准按位置切片。
func scanAll(client redis.Conn, cmd, key string) ([]string, error) {
	pairs := pairsMode(cmd)
	cursor := "0"
	var all []string
	for {
		next, values, err := scanOnce(client, cmd, key, cursor, 1000)
		if err != nil {
			return nil, err
		}
		if pairs && len(values)%2 != 0 {
			values = values[:len(values)-1]
		}
		all = append(all, values...)
		if next == "0" {
			return all, nil
		}
		cursor = next
	}
}

// anchorOfPicked 末尾批次没有下一个元素时, 锚点退回本页最后一条(没有任何数据才用入参)
func anchorOfPicked(picked []string, fallback string, step int) string {
	if len(picked) >= step {
		return picked[len(picked)-step]
	}
	return fallback
}

// scanValues 取下一页 set 元素, 无锚点表示第一页
func scanValues(client redis.Conn, cmd, key, fromAnchor string, size int) (scanPage, error) {
	return scanAnchored(client, cmd, key, fromAnchor, size, size)
}

// scanPairs hash / zset 的返回是扁平 [field, value, ...], 按一半计数才是元素个数
func scanPairs(client redis.Conn, cmd, key, fromAnchor string, size int) (scanPage, error) {
	page, err := scanAnchored(client, cmd, key, fromAnchor, size, size)
	if err != nil {
		return page, err
	}
	// 跳过锚点时可能把一对拆开, 这里保证结果长度是偶数
	if len(page.values)%2 == 1 {
		page.values = page.values[:len(page.values)-1]
	}
	return page, nil
}

// serverActionError 把底层错误翻译成用户能看懂、且能区分原因的话。
// 以前所有错误都写成"连接已断开", 一次慢命令超时就让用户以为 Redis 挂了。
func serverActionError(prefix string, err error) string {
	if err == nil {
		return prefix
	}
	msg := errText(err)
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "timeout"), strings.Contains(lower, "deadline exceeded"):
		return prefix + ": 命令执行超时(" + msg + "), 服务器可能正忙, 请稍后重试"
	case strings.Contains(lower, "connection refused"), strings.Contains(lower, "connect:"):
		return "连接已断开: " + msg
	case strings.Contains(lower, "use of closed"), strings.Contains(lower, "broken pipe"),
		strings.Contains(lower, "eof"), strings.Contains(lower, "reset by peer"):
		return "连接已断开: " + msg
	}
	return prefix + ": " + msg
}

// dbKeyCounts 取每个 DB 的 key 数量。
//
// 老实现逐个 SELECT + DBSIZE: 16 个库就是 32 次往返, 展开一个连接要等一两秒,
// 远程实例更慢。这里改成先问 databases 配置, 再用一次 INFO Keyspace 拿所有
// 非空库的数量; 只有 INFO 不可用(部分托管实例禁用/裁剪命令)时才退回逐个 DBSIZE。
func dbKeyCounts(client redis.Conn) ([]int, error) {
	dbCount := 16
	if conf, err := redis.Strings(client.Do("CONFIG", "GET", "databases")); err == nil && len(conf) > 1 {
		if n, err := strconv.Atoi(conf[1]); err == nil && n > 0 && n <= 4096 {
			dbCount = n
		}
	}
	counts := make([]int, dbCount)
	info, err := redis.String(client.Do("INFO", "Keyspace"))
	if err == nil {
		for _, line := range strings.Split(info, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "db") {
				continue
			}
			name, rest, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			index, err := strconv.Atoi(strings.TrimPrefix(name, "db"))
			if err != nil || index < 0 || index >= dbCount {
				continue
			}
			for _, field := range strings.Split(rest, ",") {
				value, ok := strings.CutPrefix(field, "keys=")
				if !ok {
					continue
				}
				if n, err := strconv.Atoi(value); err == nil {
					counts[index] = n
				}
			}
		}
		return counts, nil
	}
	// 密码错/连接断开不能回退成"16 个空库": 那会让前端误以为连接成功,
	// 直到用户点某个 DB 才在 SELECT 时看到 WRONGPASS。
	if isAuthError(err) || isConnLevelError(err) {
		return counts, err
	}
	for i := 0; i < dbCount; i++ {
		if _, err := client.Do("SELECT", i); err != nil {
			if isAuthError(err) || isConnLevelError(err) {
				return counts, err
			}
			return counts, nil
		}
		total, err := redis.Int(client.Do("DBSIZE"))
		if err != nil {
			if isAuthError(err) || isConnLevelError(err) {
				return counts, err
			}
			// 权限不足等命令错误: 保留 0, 不阻断连接
			continue
		}
		counts[i] = total
	}
	// 读完把游标留在 0 库, 避免后续请求默认落在最后一个库上
	_, _ = client.Do("SELECT", 0)
	return counts, nil
}

// isAuthError 认证失败必须单独识别: Redis 返回的 WRONGPASS/NOAUTH 是
// redis.Error(命令错误), 不会被 isConnLevelError 当成连接级错误。
func isAuthError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "wrongpass") ||
		strings.Contains(msg, "noauth") ||
		strings.Contains(msg, "authentication required") ||
		strings.Contains(msg, "invalid username-password") ||
		strings.Contains(msg, "user is disabled")
}

// connFlags 只读一次连接配置, 不碰 Redis
func connFlags(data RequestData) map[string]interface{} {
	cfg, err := GetServerCfg(data)
	return map[string]interface{}{
		"readonly":   err == nil && cfg.Readonly,
		"mode":       cfg.Mode,
		"masterName": cfg.MasterName,
	}
}

// RedisManagerConnectionServer 处理 DB 列表 / 切换 DB / 读取 key 内容。
// 统一走 withConn: 连接级错误(超时、连接被重置)会丢弃连接并重试一次,
// 不再把一次超时变成"连接已断开"、让前端把节点收起。
func RedisManagerConnectionServer(data RequestData) string {
	action := strings.Trim(str(data["action"]), " ")
	var result string
	err := withConn(data, false, func(client redis.Conn) error {
		switch action {
		case "get_value":
			index := getFromInterfaceOrFloat64ToInt(data["index"])
			if _, err := client.Do("SELECT", index); err != nil {
				return err
			}
			key := data["key"].(string)
			ThrowIf(key == "", FailedMsg)
			typeStr, _ := redis.String(client.Do("TYPE", key))
			if typeStr == "none" {
				result = JSON(ResponseData{5001, FailedMsg, nil})
				return nil
			}
			ttl, _ := redis.Int64(client.Do("TTL", key))
			// size 必须与前端分页器的 page-size 一致, 否则翻页会错位/翻不到第二页
			size := contentPageSize
			current := contentPage(data)
			result = JSON(ResponseData{SuccessCode, "读取所有key成功", getKeyValue(client, typeStr, key, ttl, current, size, newContentMatcher(data), data)})
			return nil
		case "dblist":
			counts, err := dbKeyCounts(client)
			if err != nil {
				return err
			}
			result = JSON(ResponseData{SuccessCode, "连接数据库成功", counts})
			return nil
		case "flags":
			// 连接除了建连之外不发任何命令: 前端靠它拿到只读标记
			result = JSON(ResponseData{SuccessCode, "连接配置读取成功", connFlags(data)})
			return nil
		case "select_db":
			result = selectDBPage(client, data)
			return nil
		}
		return errUnknownAction(action)
	})
	if err != nil {
		if _, ok := err.(unknownActionError); ok {
			return JSON(ResponseData{FailedCode, err.Error(), nil})
		}
		prefix := "读取失败"
		if action == "dblist" {
			prefix = "连接失败"
		}
		return JSON(ResponseData{FailedCode, serverActionError(prefix, err), nil})
	}
	return result
}

type unknownActionError string

func (e unknownActionError) Error() string { return string(e) }

func errUnknownAction(action string) error {
	return unknownActionError("错误,无法解析到动作:" + action)
}

// selectDBPage 游标分页读取一个 DB 里的 key。
// 带 filter 时额外把命中的 key 全部数一遍: 之前只拿"本次扫到的条数"当总数,
// 前端就会显示"已加载 2 / 共 2", 用户以为库里只有这两条。
func selectDBPage(client redis.Conn, data RequestData) string {
	index := getFromInterfaceOrFloat64ToInt(data["index"])
	if _, err := client.Do("SELECT", index); err != nil { //选择数据库
		return JSON(ResponseData{FailedCode, "切换数据库失败: " + errText(err), nil})
	}
	// 支持游标分页: 前端传 cursor 与 size 逐页拉取, 避免一次把几十万 key 怼给浏览器
	cursor := "0"
	if v, ok := data["cursor"].(string); ok && v != "" {
		cursor = v
	}
	size := keyPageSize(data)
	var resKeys = map[string][]string{}

	filter := "*"
	if v, ok := data["filter"].(string); ok && strings.TrimSpace(v) != "" {
		// 老前端传的是裸匹配串, 这里补上通配符: 用户输入 user:* 或 user 都能命中
		if !strings.ContainsAny(v, "*?[") {
			v = "*" + v + "*"
		}
		filter = v
	}

	// SCAN 的 COUNT 只是提示值, 单次可能吐出远超 size 的 key;
	// 循环扫描直到攒够 size 条或游标归零, 保证"加载更多"的进度是真实递增的
	nextCur := cursor
	for {
		repl, err := client.Do("SCAN", nextCur, "MATCH", filter, "COUNT", size)
		if err != nil {
			return JSON(ResponseData{FailedCode, err.Error(), nil})
		}
		items, ok := repl.([]interface{})
		if !ok || len(items) != 2 {
			return JSON(ResponseData{FailedCode, "错误,无法解析SCAN返回值", nil})
		}
		nextCur, _ = redis.String(items[0], nil)
		keys, err := redis.Strings(items[1], nil)
		if err != nil {
			return JSON(ResponseData{FailedCode, "错误,无法解析SCAN返回值", nil})
		}
		for _, v := range keys {
			resKeys[v] = append(resKeys[v], v)
		}
		if nextCur == "0" || len(resKeys) >= size {
			break
		}
	}

	// DBSIZE 是整库数量; 带过滤时单独扫一遍数命中总数
	total, _ := redis.Int(client.Do("DBSIZE"))
	if filter != "*" {
		counted, err := countMatchedKeys(client, filter)
		if err != nil {
			return JSON(ResponseData{FailedCode, serverActionError("统计匹配 key 失败", err), nil})
		}
		total = counted
	}
	return JSON(ResponseData{SuccessCode, "读取所有key成功", RequestData{
		"keys": resKeys, "cursor": nextCur, "size": size, "count": total,
	}})
}

// countMatchedKeys 数出整个 DB 里匹配 filter 的 key 数量(同一 key 只算一次)
func countMatchedKeys(client redis.Conn, filter string) (int, error) {
	seen := map[string]struct{}{}
	cursor := "0"
	for {
		repl, err := client.Do("SCAN", cursor, "MATCH", filter, "COUNT", 1000)
		if err != nil {
			return 0, err
		}
		items, ok := repl.([]interface{})
		if !ok || len(items) != 2 {
			return 0, errors.New("无法解析SCAN返回值")
		}
		cursor, _ = redis.String(items[0], nil)
		keys, err := redis.Strings(items[1], nil)
		if err != nil {
			return 0, err
		}
		for _, v := range keys {
			seen[v] = struct{}{}
		}
		if cursor == "0" {
			return len(seen), nil
		}
	}
}

func RedisManagerRemoveKey(data RequestData) string {
	err := withConn(data, true, func(client redis.Conn) error {
		key := requiredKey(data)
		_, err := client.Do("UNLINK", key) // UNLINK (异步) 替代 DEL (同步)
		return err
	})
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "删除成功", nil})
}

func RedisManagerFlushDB(data RequestData) string {
	err := withConn(data, true, func(client redis.Conn) error {
		_, err := client.Do("FLUSHDB")
		return err
	})
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "Successfully cleared the database", nil})
}

func RedisManagerRemoveRow(data RequestData) string {
	valType := data["type"].(string)
	ThrowIf(valType == "", "Unable to parse data type")
	err := withConn(data, true, func(client redis.Conn) error {
		key := requiredKey(data)
		var err error
		switch valType {
		case "list":
			_, err = client.Do("LREM", key, 1, data["data"])
		case "set":
			_, err = client.Do("SREM", key, data["data"])
		case "zset":
			_, err = client.Do("ZREM", key, data["data"].(string))
		case "hash":
			_, err = client.Do("HDEL", key, rowField(data))
		case "stream":
			_, err = client.Do("XDEL", key, data["data"])
		}
		return err
	})
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "Successfully deleted", nil})
}

func RedisManagerUpdateKey(data RequestData) string {
	var err error
	action := data["action"].(string)
	var extraData = map[string]interface{}{}
	// 每次操作包一层 withConn: 连接级错误会自动换一条连接重试,
	// 用户的编辑不会因为一次网络抖动就被判"操作失败"
	err = withConn(data, true, func(client redis.Conn) error {
		key := requiredKey(data)
		return updateKeyOn(client, key, action, data, extraData)
	})
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "Operation successful", extraData})
}

// updateKeyOn 在给定连接上执行 updatekey 的具体动作
func updateKeyOn(client redis.Conn, key, action string, data RequestData, extraData map[string]interface{}) error {
	var err error
	switch action {
	case "ttl": //更新ttl时间
		ttl := getFromInterfaceOrFloat64ToInt(data["ttl"])
		if ttl < -1 {
			_, err = client.Do("PERSIST", key)
		} else {
			_, err = client.Do("EXPIRE", key, ttl)
		}
		ThrowIf(err)
	case "value": //更新value
		valType := data["type"].(string)
		ThrowIf(valType == "", "Unable to parse data type")
		switch valType {
		case "list":
			_, err = client.Do("LPUSH", key, data["data"])
		case "set":
			_, err = client.Do("SADD", key, data["data"])
		case "zset":
			_, err = client.Do("ZADD", key, data["rowkey"], data["data"])
		case "string":
			_, err = client.Do("SET", key, data["data"])
		case "hash":
			rowkey := data["rowkey"].(string)
			ThrowIf(rowkey == "", "parameter error")
			_, err = client.Do("HSET", key, rowkey, data["data"])
		}
	case "addrow": // 添加新的列
		valType := data["type"].(string)
		ThrowIf(valType == "", "Unable to parse data type")
		switch valType {
		case "list":
			_, err = client.Do("RPUSH", key, data["data"])
		case "set":
			var ok int
			ok, err = redis.Int(client.Do("SADD", key, data["data"]))
			ThrowIf(ok == 0, "Adding failed, data already exists")
		case "stream":
			// 新 ID 前端放在 score 里, 留空由服务端生成
			newId := toString(data["score"])
			if len(strings.TrimSpace(newId)) == 0 {
				newId = "*"
			}
			params := []interface{}{key, newId}
			fvs := strings.Split(data["data"].(string), "\n")
			if len(fvs)%2 == 1 {
				return errors.New("stream值必须成对设置")
			}
			for _, fv := range fvs {
				params = append(params, fv)
			}
			newId, err = redis.String(client.Do("XADD", params...))
			extraData["id"] = newId
		case "zset":
			_, err = client.Do("ZADD", key, scoreOf(zsetScore(data)), data["data"])
		case "hash":
			rowkey := toString(data["rowkey"])
			if rowkey == "" {
				return errors.New("参数错误")
			}
			_, err = client.Do("HSET", key, rowkey, data["data"])
		}
	case "updateRowValue":
		valType := data["type"].(string)
		ThrowIf(valType == "", "Unable to parse data type")
		switch strings.ToLower(valType) {
		case "list":
			_, ok := data["rowkey"]
			if !ok {
				return errors.New("请选择要编辑的数据")
			}
			rowkey := getFromInterfaceOrFloat64ToInt(data["rowkey"])
			_, err = client.Do("LSET", key, rowkey, data["data"])
		case "set":
			rowkey, ok := data["rowkey"].(string)
			if !ok {
				return errors.New("请选择要编辑的数据")
			}
			_, _ = client.Do("SREM", key, rowkey)

			_, err = client.Do("SADD", key, data["data"])
		case "zset":
			rowkey := toString(data["rowkey"])
			_, _ = client.Do("ZREM", key, rowkey)
			_, err = client.Do("ZADD", key, scoreOf(data["score"]), data["data"])
		case "stream":
			return errors.New("不支持修改Steam内容")
		case "hash":
			hashKey := toString(data["rowkey"])
			ThrowIf(hashKey == "", "请选择要编辑的字段")
			_, err = client.Do("HSET", key, hashKey, data["data"])
		}
	default:
		return fmt.Errorf("Unable to parse action")
	}
	return err
}

func RedisManagerAddKey(data RequestData) string {
	valType := data["type"].(string)
	ThrowIf(valType == "", "Unable to parse data type")
	var streamID string
	err := withConn(data, true, func(client redis.Conn) error {
		key := requiredKey(data)
		var err error
		switch valType {
		case "list":
			_, err = client.Do("LPUSH", key, data["data"].(string))
		case "set":
			_, err = client.Do("SADD", key, data["data"].(string))
		case "zset":
			_, err = client.Do("ZADD", key, scoreOf(data["rowKey"]), data["data"].(string))
		case "string":
			_, err = client.Do("SET", key, data["data"].(string))
		case "stream":
			newId := toString(data["rowKey"])
			if len(strings.TrimSpace(newId)) == 0 {
				newId = "*"
			}
			params := []interface{}{key, newId}
			fvs := strings.Split(data["data"].(string), "\n")
			if len(fvs)%2 == 1 {
				return errors.New("stream值必须成对设置")
			}
			for _, fv := range fvs {
				params = append(params, fv)
			}
			streamID, err = redis.String(client.Do("XADD", params...))
		case "hash":
			rowkey := toString(data["rowKey"])
			if rowkey == "" {
				return errors.New("参数错误")
			}
			_, err = client.Do("HSET", key, rowkey, toString(data["data"]))
		}
		return err
	})
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "操作成功", map[string]interface{}{"id": streamID}})
}

func JSON(data ResponseData) string {
	b, _ := json.Marshal(data)
	return string(b)
}

func readConfigJSON() error {
	f, err := os.OpenFile(ConnectionFile, os.O_RDWR, os.ModePerm)
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	err = decoder.Decode(&connectionList)
	if err != nil {
		return err
	}
	if len(connectionList) > 0 {
		last := connectionList[len(connectionList)-1]
		totalConnection = int(last.ID) + 1
	}
	return nil
}

func RedisManagerGetCommandList(_ RequestData) string {
	return JSON(ResponseData{SuccessCode, "成功", map[string]interface{}{
		"helpers": FromRedisSourceCommandHelper(),
	}})
}

func writeConfigJSON() error {
	//os.O_TRUNC 清空内容
	f, err := os.OpenFile(ConnectionFile, os.O_CREATE|os.O_TRUNC|os.O_RDWR, os.ModePerm)
	if err != nil {
		return err
	}
	defer f.Close()
	encoder := gob.NewEncoder(f)
	err = encoder.Encode(&connectionList)
	if err != nil {
		return err
	}
	totalConnection = len(connectionList)
	return nil
}
