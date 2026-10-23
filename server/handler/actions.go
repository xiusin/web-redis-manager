package handler

import (
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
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
	client, _ := getRedisClient(data, false, false)
	defer client.Close()
	d, err := redis.String(client.Do("INFO"))
	ThrowIf(err)

	c, err := redis.Strings(client.Do("CONFIG", "GET", "*"))
	ThrowIf(err)

	logs, err := redis.Values(client.Do("SLOWLOG", "GET", 50))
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
	config := connection{
		Ip:       str(data["ip"]),
		Port:     str(data["port"]),
		Username: str(data["username"]),
		Auth:     str(data["auth"]),
	}
	return JSON(ResponseData{SuccessCode, probeConnection(config), nil})
}

// probeConnection 真正握一次手: 连不上/密码错/只读从库等情况在保存前就告诉用户,
// 而不是存下一条永远连不上的配置, 之后每次展开都失败
func probeConnection(config connection) string {
	addr := net.JoinHostPort(config.Ip, config.Port)
	client, err := redis.Dial("tcp", addr,
		redis.DialConnectTimeout(5*time.Second),
		redis.DialReadTimeout(5*time.Second),
		redis.DialWriteTimeout(5*time.Second))
	ThrowIf(err, "无法连接到 "+addr+": "+errText(err))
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
	return "连接成功"
}

func RedisManagerConfigSave(data RequestData) string {
	var config connection
	config.Ip = data["ip"].(string)
	config.Title = data["title"].(string)
	config.Port = data["port"].(string)
	config.Auth = data["auth"].(string)
	config.Username = data["username"].(string)
	config.Readonly, _ = strconv.ParseBool(data["readonly"].(string))
	totalConnection = totalConnection + 1
	config.ID = int64(totalConnection)
	ThrowIf(config.Title == "", "名称不能为空")

	// 保存前先握一次手: 密码错/端口不通的配置不应该被存下来。
	// 这一步要放在判重之前 —— 否则用户改了密码再保存, 只会看到"已存在相同连接",
	// 完全不知道真正的原因是密码错了。
	probeConnection(config)
	for _, conn := range connectionList {
		if conn.Ip == config.Ip && conn.Port == config.Port {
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

func getFromInterfaceOrFloat64ToInt(id interface{}) int {
	switch id := id.(type) {
	case float64:
		return int(id)
	case string:
		idInfo, _ := strconv.Atoi(id)
		return idInfo
	default:
		panic(fmt.Errorf("invalid type: %T", id))
	}
}

func RedisManagerRenameKey(data RequestData) string {
	client, key := getRedisClient(data, true, true)
	defer client.Close()

	newKey := data["newKey"].(string)
	ThrowIf(len(newKey) == 0, "new key is empty")

	exists, _ := redis.Int64(client.Do("EXISTS", newKey))
	ThrowIf(exists != 0, "新名称已存在")

	_, err := client.Do("RENAME", key, newKey)
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "重命名成功", nil})
}

func RedisManagerMoveKey(data RequestData) string {
	client, key := getRedisClient(data, true, true)
	defer client.Close()

	_, err := client.Do("MOVE", key, data["todb"].(string))
	ThrowIf(err)

	return JSON(ResponseData{SuccessCode, "移动成功", nil})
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
				// 复用同一条连接会让订阅协程随时读到 "use of closed connection"
				subConn, err := redis.Dial("tcp", fmt.Sprintf("%s:%s", cfg.Ip, cfg.Port),
					redis.DialConnectTimeout(5*time.Second))
				if err != nil {
					logger.Warning("pubsub dial failed: ", err)
					return
				}
				defer subConn.Close()
				if cfg.Auth != "" {
					if cfg.Username != "" {
						_, _ = subConn.Do("AUTH", cfg.Username, cfg.Auth)
					} else {
						_, _ = subConn.Do("AUTH", cfg.Auth)
					}
				}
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
		conn, _ = getRedisClient(data, false, false)
		cliClients.conns[id] = conn
	}
	command, ok := data["command"]
	ThrowIf(!ok, "command empty!")

	var commands []interface{}

	err := json.Unmarshal([]byte(command.(string)), &commands)
	ThrowIf(err)
	ThrowIf(len(commands) == 0, "command empty!")

	cmdName, ok := commands[0].(string)
	ThrowIf(!ok, "命令格式错误")

	var flags []interface{}
	for _, v := range commands[1:] {
		// 参数不一定是字符串(用户可能写 SET k 1), 统一转成字符串再转义
		rightfulParam := strings.Replace(fmt.Sprintf("%v", v), "\"", "\\\"", -1)
		rightfulParam = strings.Replace(rightfulParam, "'", "\\'", -1)
		flags = append(flags, rightfulParam)
	}
	val, err := conn.Do(cmdName, flags...)
	if err != nil {
		return JSON(ResponseData{SuccessCode, SuccessMsg, fmt.Sprintf("(error) %s", err)})
	}
	if val == nil {
		return JSON(ResponseData{SuccessCode, SuccessMsg, `(nil)`})
	}
	switch val := val.(type) {
	case []byte, string:
		res, _ := redis.String(val, nil)
		return JSON(ResponseData{SuccessCode, SuccessMsg, res})

	case int64, int, int32:
		res, _ := redis.Int64(val, nil)
		return JSON(ResponseData{SuccessCode, SuccessMsg, fmt.Sprintf("(integer) %d", res)})

	case []interface{}:
		var ret = ""
		parseInterfaces(val, &ret)
		return JSON(ResponseData{SuccessCode, SuccessMsg, ret})
	default:
		return JSON(ResponseData{SuccessCode, SuccessMsg, val})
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
	connectionList = configs
	if pool, ok := redisPools[id]; ok {
		// 释放该连接的连接池, 否则被删连接仍占着 tcp 连接
		_ = pool.Close()
		delete(redisPools, id)
	}
	_ = writeConfigJSON()
	return JSON(ResponseData{SuccessCode, SuccessMsg, nil})
}

var redisPools = map[int64]*redis.Pool{}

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

	if pool, ok = redisPools[config.ID]; !ok {
		pool = &redis.Pool{
			Dial: func() (conn redis.Conn, err error) {
				// 建连失败必须返回 error: 用 ThrowIf 抛 panic 会被池子当成"建连成功但连接为空",
				// 后续每次取连接都拿到坏连接, 节点就一直卡在 loading
				conn, err = redis.Dial("tcp", config.Ip+":"+config.Port,
					redis.DialConnectTimeout(5*time.Second),
					redis.DialReadTimeout(30*time.Second),
					redis.DialWriteTimeout(30*time.Second))
				if err != nil {
					return nil, err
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
				_, _ = conn.Do("CLIENT", "SETNAME", fmt.Sprintf("RDM:(%d):CLIENT(%d)", config.ID, rand.Intn(19999)))
				return conn, nil
			},
			TestOnBorrow: func(c redis.Conn, t time.Time) error {
				if time.Since(t) < 3*time.Minute {
					return nil
				}
				// 空闲太久的连接可能已被服务端踢掉, PING 不通时返回 error 让池子丢弃它
				_, err := c.Do("PING")
				return err
			},
			MaxIdle: 3, MaxActive: 0, IdleTimeout: time.Minute * 10, Wait: true,
		}
		redisPools[config.ID] = pool
	}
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

// getKeyValue 按类型读取一页数据, 分页在服务端完成: 大 list/hash/zset 不再整包回传
func getKeyValue(client redis.Conn, typeStr, key string, ttl int64, page, size int) RequestData {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * size
	meta := func(total int64) RequestData {
		return RequestData{"type": typeStr, "ttl": ttl, "count": total, "size": size, "current": page}
	}
	switch typeStr {
	case "string":
		val, err := redis.String(client.Do("GET", key))
		ThrowIf(err)
		return RequestData{"type": typeStr, "data": val, "ttl": ttl, "size": size, "current": 1}
	case "list":
		total, _ := redis.Int64(client.Do("LLEN", key))
		val, err := redis.Strings(client.Do("LRANGE", key, offset, endIndex(offset, size, total)))
		ThrowIf(err)
		ret := meta(total)
		ret["data"] = val
		return ret
	case "hash":
		total, _ := redis.Int64(client.Do("HLEN", key))
		vals, err := scanPairs(client, "HSCAN", key, offset, size)
		ThrowIf(err)
		ret := meta(total)
		ret["data"] = vals
		return ret
	case "set":
		total, _ := redis.Int64(client.Do("SCARD", key))
		vals, err := scanValues(client, "SSCAN", key, offset, size)
		ThrowIf(err)
		ret := meta(total)
		ret["data"] = vals
		return ret
	case "zset":
		total, _ := redis.Int64(client.Do("ZCARD", key))
		vals, err := scanPairs(client, "ZSCAN", key, offset, size)
		ThrowIf(err)
		var retData []map[string]string
		// HSCAN/ZSCAN 返回扁平数组 [member, value, ...], 奇数位是值
		for i, v := range vals {
			if i%2 == 1 {
				retData = append(retData, map[string]string{"value": vals[i-1], "score": v})
			}
		}
		ret := meta(total)
		ret["data"] = retData
		return ret
	case "stream":
		total, _ := redis.Int64(client.Do("XLEN", key))
		// XRANGE 只能从头往后取, 取到本页末尾后再按页切片
		val, err := client.Do("XRANGE", key, "-", "+", "COUNT", offset+size)
		ThrowIf(err)
		var retData []map[string][]string
		if vds, ok := val.([]interface{}); ok {
			if offset < len(vds) {
				if offset+size < len(vds) {
					vds = vds[offset : offset+size]
				} else {
					vds = vds[offset:]
				}
			} else {
				vds = nil
			}
			for _, v := range vds {
				item := map[string][]string{}
				pair := v.([]interface{})
				xid := string(pair[0].([]byte))
				item[xid] = []string{}
				fv, _ := pair[1].([]interface{})
				for _, v := range fv {
					item[xid] = append(item[xid], string(v.([]byte)))
				}
				retData = append(retData, item)
			}
		}
		ret := meta(total)
		ret["data"] = retData
		return ret
	}
	ThrowIf(true, "不支持的key类型: "+typeStr)
	return nil
}

// scanOnce 执行一次 SCAN 族命令, 返回游标与扁平结果
func scanOnce(client redis.Conn, cmd, key, cursor string, count int) (string, []string, error) {
	repl, err := client.Do(cmd, key, cursor, "COUNT", count)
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

// scanValues 跳过 offset 个元素后取 size 个, 让 set 也能翻页
func scanValues(client redis.Conn, cmd, key string, offset, size int) ([]string, error) {
	cursor := "0"
	skipped := 0
	var picked []string
	for {
		next, values, err := scanOnce(client, cmd, key, cursor, size)
		if err != nil {
			return nil, err
		}
		for _, v := range values {
			if skipped < offset {
				skipped++
				continue
			}
			picked = append(picked, v)
			if len(picked) >= size {
				return picked, nil
			}
		}
		if next == "0" {
			return picked, nil
		}
		cursor = next
	}
}

// scanPairs hash / zset 的返回是扁平 [field, value, ...], 按一半计数才是元素个数
func scanPairs(client redis.Conn, cmd, key string, offset, size int) ([]string, error) {
	cursor := "0"
	skipped := 0
	var picked []string
	for {
		next, values, err := scanOnce(client, cmd, key, cursor, size)
		if err != nil {
			return nil, err
		}
		for i := 0; i+1 < len(values); i += 2 {
			if skipped < offset {
				skipped++
				continue
			}
			picked = append(picked, values[i], values[i+1])
			if len(picked)/2 >= size {
				return picked, nil
			}
		}
		if next == "0" {
			return picked, nil
		}
		cursor = next
	}
}

func RedisManagerConnectionServer(data RequestData) string {
	client, _ := getRedisClient(data, false, false)
	defer client.Close()
	var err error
	action := strings.Trim(data["action"].(string), " ")
	switch action {
	case "get_value":
		index := getFromInterfaceOrFloat64ToInt(data["index"])
		_, err = client.Do("SELECT", index)
		ThrowIf(err)
		key := data["key"].(string)
		ThrowIf(key == "", FailedMsg)
		typeStr, _ := redis.String(client.Do("TYPE", key))
		if typeStr == "none" {
			return JSON(ResponseData{5001, FailedMsg, nil})
		}
		ttl, _ := redis.Int64(client.Do("TTL", key))
		// size 必须与前端分页器的 page-size 一致, 否则翻页会错位/翻不到第二页
		size := contentPageSize
		current := contentPage(data)
		return JSON(ResponseData{SuccessCode, "读取所有key成功", getKeyValue(client, typeStr, key, ttl, current, size)})
	case "dblist":
		// 先向服务端确认库数量: 默认 16, 可通过 databases 配置扩展
		dbCount := 16
		if conf, err := redis.Strings(client.Do("CONFIG", "GET", "databases")); err == nil && len(conf) > 1 {
			if n, err := strconv.Atoi(conf[1]); err == nil && n > 0 {
				dbCount = n
			}
		}
		var dbs []int
		for i := 0; i < dbCount; i++ {
			// SELECT 失败说明连接已经不可用, 必须返回错误:
			// 之前直接 break 后返回 200 + 空列表, 前端会当成"连上了但一个库都没有"
			if _, err := client.Do("SELECT", i); err != nil {
				return JSON(ResponseData{FailedCode, "连接已断开: " + errText(err), nil})
			}
			total, err := redis.Int(client.Do("DBSIZE"))
			if err != nil {
				return JSON(ResponseData{FailedCode, "读取数据库大小失败: " + errText(err), nil})
			}
			dbs = append(dbs, total)
		}
		// 读完把游标留在 0 库, 避免后续请求默认落在最后一个库上
		_, _ = client.Do("SELECT", 0)
		return JSON(ResponseData{SuccessCode, "连接数据库成功", dbs})
	case "select_db":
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
		if v, ok := data["filter"].(string); ok && v != "" {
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
			nextCur = string(repl.([]interface{})[0].([]byte))
			keys, err := redis.Strings(repl.([]interface{})[1], nil)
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

		// DBSIZE 是整库数量; 带过滤时按已扫到的数量作为规模参考
		total, _ := redis.Int(client.Do("DBSIZE"))
		if filter != "*" {
			total = len(resKeys)
		}
		return JSON(ResponseData{SuccessCode, "读取所有key成功", RequestData{
			"keys": resKeys, "cursor": nextCur, "size": size, "count": total,
		}})
	}
	return JSON(ResponseData{FailedCode, "错误,无法解析到动作:" + action, nil})
}

func RedisManagerRemoveKey(data RequestData) string {
	client, key := getRedisClient(data, true, true)
	defer client.Close()
	_, err := client.Do("UNLINK", key) // UNLINK (异步) 替代 DEL (同步)
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "删除成功", nil})
}

func RedisManagerFlushDB(data RequestData) string {
	client, _ := getRedisClient(data, true, false)
	defer client.Close()
	_, err := client.Do("FLUSHDB")
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "Successfully cleared the database", nil})
}

func RedisManagerRemoveRow(data RequestData) string {
	client, key := getRedisClient(data, true, true)
	defer client.Close()
	var err error
	valType := data["type"].(string)
	ThrowIf(valType == "", "Unable to parse data type")
	switch valType {
	case "list":
		_, err = client.Do("LREM", key, 1, data["data"])
	case "set":
		_, err = client.Do("SREM", key, data["data"])
	case "zset":
		_, err = client.Do("ZREM", key, data["data"].(string))
	case "hash":
		_, err = client.Do("HDEL", key, data["data"])
	case "stream":
		_, err = client.Do("XDEL", key, data["data"])
	}
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "Successfully deleted", nil})
}

func RedisManagerUpdateKey(data RequestData) string {
	client, key := getRedisClient(data, true, true)
	defer client.Close()
	var err error
	action := data["action"].(string)
	var extraData = map[string]interface{}{}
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
			newId := data["score"].(string)
			if len(newId) == 0 {
				newId = "*"
			}
			params := []interface{}{key, newId}
			fvs := strings.Split(data["data"].(string), "\n")
			if len(fvs)%2 == 1 {
				return JSON(ResponseData{FailedCode, "stream值必须成对设置", nil})
			}
			for _, fv := range fvs {
				params = append(params, fv)
			}
			newId, err = redis.String(client.Do("XADD", params...))
			extraData["id"] = newId
		case "zset":
			score := getFromInterfaceOrFloat64ToInt(data["rowkey"])
			_, err = client.Do("ZADD", key, score, data["data"])
		case "hash":
			rowkey := data["rowkey"].(string)
			if rowkey == "" {
				return JSON(ResponseData{FailedCode, "参数错误", nil})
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
				return JSON(ResponseData{FailedCode, "请选择要编辑的数据", nil})
			}
			rowkey := getFromInterfaceOrFloat64ToInt(data["rowkey"])
			_, err = client.Do("LSET", key, rowkey, data["data"])
		case "set":
			rowkey, ok := data["rowkey"].(string)
			if !ok {
				return JSON(ResponseData{FailedCode, "请选择要编辑的数据", nil})
			}
			_, _ = client.Do("SREM", key, rowkey)

			_, err = client.Do("SADD", key, data["data"])
		case "zset":
			rowkey := data["rowkey"].(string)
			score := getFromInterfaceOrFloat64ToInt(data["score"])
			_, _ = client.Do("ZREM", key, rowkey)
			_, err = client.Do("ZADD", key, score, data["data"])
		case "stream":
			return JSON(ResponseData{FailedCode, "不支持修改Steam内容", nil})
		case "hash":
			hashKey := data["rowkey"].(string)
			_, err = client.Do("HSET", key, hashKey, data["data"])
		}
	default:
		return JSON(ResponseData{FailedCode, "Unable to parse action", nil})
	}
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "Operation successful", extraData})
}

func RedisManagerAddKey(data RequestData) string {
	client, key := getRedisClient(data, true, true)
	var err error
	defer client.Close()
	valType := data["type"].(string)
	ThrowIf(valType == "", "Unable to parse data type")
	switch valType {
	case "list":
		_, err = client.Do("LPUSH", key, data["data"].(string))
	case "set":
		_, err = client.Do("SADD", key, data["data"].(string))
	case "zset":
		score := getFromInterfaceOrFloat64ToInt(data["rowKey"])
		_, err = client.Do("ZADD", key, score, data["data"].(string))
	case "string":
		_, err = client.Do("SET", key, data["data"].(string))
	case "stream":
		newId := data["rowKey"].(string)
		if len(newId) == 0 {
			newId = "*"
		}
		params := []interface{}{key, newId}
		fvs := strings.Split(data["data"].(string), "\n")
		if len(fvs)%2 == 1 {
			return JSON(ResponseData{FailedCode, "stream值必须成对设置", nil})
		}
		for _, fv := range fvs {
			params = append(params, fv)
		}
		_, err = redis.String(client.Do("XADD", params...))
	case "hash":
		rowkey := data["rowKey"].(string)
		ThrowIf(rowkey == "", "参数错误")
		_, err = client.Do("HSET", key, rowkey, data["data"].(string))
	}
	ThrowIf(err)
	return JSON(ResponseData{SuccessCode, "操作成功", nil})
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
