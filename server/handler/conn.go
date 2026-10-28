package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gomodule/redigo/redis"
)

const (
	dialConnectTimeout = 5 * time.Second
	dialWriteTimeout   = 30 * time.Second
	// commandReadTimeout 单条命令的读超时。之前是 30s, 而 KEYS / SORT / 大 SCAN
	// 这类命令很容易超时, 超时后连接变脏, 前端看到的却是"连接已断开"。
	commandReadTimeout = 5 * time.Minute
)

// errBadConn 告诉连接池这条连接已经不可用, 下次 Get 时丢弃重建
var errBadConn = errors.New("rdm: connection is in a bad state")

// isBrokenConn 判断连接是否已经处于错误状态。
// redis.Conn 自带 Err(), 超时/协议错之后它会返回非 nil, 此时连接不可再复用。
func isBrokenConn(c redis.Conn) bool {
	if c == nil {
		return true
	}
	return c.Err() != nil
}

// discardConn 把出错的连接关掉。不关的话它会被池子收回继续复用,
// 之后每条命令都读到同一条脏连接。
func discardConn(c redis.Conn) {
	if c != nil {
		_ = c.Close()
	}
}

// withConn 取一条连接执行 fn, 出错时丢弃连接并重试一次。
//
// 这里区分两类错误:
//   - 连接级错误(超时/协议错/连接已关): 连接已脏, 必须重建后重试;
//   - 命令级错误(WRONGTYPE、参数错等): 连接是好的, 原样返回给调用方展示。
func withConn(data RequestData, selectIndex bool, fn func(redis.Conn) error) error {
	// 重试时必须先把池子丢掉。哨兵模式下主从切换后, 池里 Dial 闭包用的还是
	// 旧的主库地址, 只丢连接不清池子, 重试会再次拨向已被关掉的旧主库 ——
	// 用户看到的就是"第一笔失败、第二笔好了"。
	//
	// 这里把池子放进循环, 保证每次重试都拿到一个"按当前拓扑重建"的池。
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			dropRedisPool(data)
		}
		conn, _ := getRedisClient(data, selectIndex, false)
		err := fn(conn)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		lastErr = err
		if !isConnLevelError(err) {
			_ = conn.Close()
			return err
		}
		discardConn(conn)
	}
	return lastErr
}

// isConnLevelError 判断错误是否意味着连接本身已经不可用
func isConnLevelError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, redis.ErrNil) {
		return false
	}
	var redisErr redis.Error
	if errors.As(err, &redisErr) {
		// 服务端返回的命令错误(-ERR/-WRONGTYPE/...), 连接还是好的
		return false
	}
	// 走到这里的都是连接级错误: 网络超时/EOF/连接已关, 连接已脏, 必须重建。
	// 上面两处只负责把 redis.Error(命令错误) 和 redis.ErrNil 放行出去。
	return true
}

// requiredKey 取必填的 key 参数
func requiredKey(data RequestData) string {
	key := str(data["key"])
	ThrowIf(key == "", "please select the key to operate")
	return key
}

// readonlyCommands 只读模式下允许执行的命令(全大写)
var readonlyCommands = map[string]struct{}{
	"PING": {}, "ECHO": {}, "INFO": {}, "DBSIZE": {}, "TYPE": {}, "TTL": {}, "PTTL": {},
	"EXISTS": {}, "SCAN": {}, "KEYS": {}, "RANDOMKEY": {},
	"GET": {}, "MGET": {}, "STRLEN": {}, "GETRANGE": {}, "GETBIT": {}, "BITCOUNT": {},
	"LRANGE": {}, "LLEN": {}, "LINDEX": {}, "LPOS": {},
	"SMEMBERS": {}, "SCARD": {}, "SISMEMBER": {}, "SRANDMEMBER": {},
	"HGET": {}, "HMGET": {}, "HGETALL": {}, "HKEYS": {}, "HVALS": {}, "HLEN": {}, "HEXISTS": {}, "HSCAN": {},
	"ZRANGE": {}, "ZRANGEBYSCORE": {}, "ZCARD": {}, "ZSCORE": {}, "ZCOUNT": {}, "ZSCAN": {}, "ZRANK": {},
	"XRANGE": {}, "XREVRANGE": {}, "XLEN": {}, "XINFO": {},
	"CONFIG": {}, "CLIENT": {}, "COMMAND": {}, "SLOWLOG": {}, "MEMORY": {}, "OBJECT": {}, "DEBUG": {},
	"PUBSUB": {}, "LOLWUT": {}, "TIME": {},
}

// CheckReadonlyCommand 只读模式下判断命令是否为写操作。
// 返回非空字符串表示被拒绝。
//
// 注意这里的判定必须偏向"拒绝": CLI 是通用入口, 漏掉一个写命令就等于只读模式失效。
func CheckReadonlyCommand(data RequestData) string {
	name, _, err := parseCommandPayload(data["command"])
	if err != nil {
		return ""
	}
	upper := strings.ToUpper(strings.TrimSpace(name))
	if _, ok := readonlyCommands[upper]; ok {
		return ""
	}
	return "当前连接是只读模式, 不允许执行命令: " + upper
}
