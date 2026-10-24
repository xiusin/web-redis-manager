package handler

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gomodule/redigo/redis"
)

// 导出文件的格式版本。改动结构时必须同步 bump,
// 导入侧遇到不认识的版本要明确报错, 而不是猜着解一半。
const exportFormatVersion = 1

type exportEntry struct {
	Key  string      `json:"key"`
	Type string      `json:"type"`
	TTL  int64       `json:"ttl"`
	Data interface{} `json:"data"`
}

type exportDocument struct {
	Format  string        `json:"format"`
	Version int           `json:"version"`
	Host    string        `json:"host"`
	DB      int           `json:"db"`
	Pattern string        `json:"pattern"`
	Count   int           `json:"count"`
	Missing []string      `json:"missing,omitempty"`
	Keys    []exportEntry `json:"keys"`
}

// exportLimit 单次导出的 key 上限。
// 没有上限时对一个大库误点导出会把内存吃干净 —— 这是服务端进程, 不能赌用户手稳。
const exportLimit = 5000

func newExportDocument(host string, db int, pattern string) exportDocument {
	return exportDocument{
		Format:  "rdm-export",
		Version: exportFormatVersion,
		Host:    host,
		DB:      db,
		Pattern: pattern,
		Keys:    []exportEntry{},
	}
}

// scanAllKeys 遍历整个 DB, 收集匹配 pattern 的 key。
// SCAN 期间 key 可能被删/被改, 用 map 去重保持稳定。
func scanAllKeys(client redis.Conn, pattern string) ([]string, error) {
	if pattern == "" {
		pattern = "*"
	}
	seen := map[string]struct{}{}
	var ordered []string
	cursor := "0"
	for {
		repl, err := client.Do("SCAN", cursor, "MATCH", pattern, "COUNT", 1000)
		if err != nil {
			return nil, err
		}
		items, ok := repl.([]interface{})
		if !ok || len(items) != 2 {
			return nil, errors.New("无法解析SCAN返回值")
		}
		cursor, _ = redis.String(items[0], nil)
		keys, err := redis.Strings(items[1], nil)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			if _, dup := seen[k]; dup {
				continue
			}
			seen[k] = struct{}{}
			ordered = append(ordered, k)
		}
		if cursor == "0" {
			return ordered, nil
		}
	}
}

// dumpKeyData 按类型把 key 的全部内容读出来。
// 返回 nil, nil 表示 key 在读取前就消失了(SCAN 过程中被删), 调用方跳过即可。
func dumpKeyData(client redis.Conn, key string) (entry exportEntry, err error) {
	typeStr, err := redis.String(client.Do("TYPE", key))
	if err != nil {
		return entry, err
	}
	if typeStr == "none" {
		return entry, nil
	}
	ttl, _ := redis.Int64(client.Do("TTL", key))
	entry = exportEntry{Key: key, Type: typeStr, TTL: ttl}

	switch typeStr {
	case "string":
		val, err := redis.String(client.Do("GET", key))
		if err != nil {
			return entry, err
		}
		entry.Data = val
	case "list":
		val, err := redis.Strings(client.Do("LRANGE", key, 0, -1))
		if err != nil {
			return entry, err
		}
		if val == nil {
			val = []string{}
		}
		entry.Data = val
	case "set":
		val, err := redis.Strings(client.Do("SMEMBERS", key))
		if err != nil {
			return entry, err
		}
		if val == nil {
			val = []string{}
		}
		entry.Data = val
	case "zset":
		flat, err := redis.Strings(client.Do("ZRANGE", key, 0, -1, "WITHSCORES"))
		if err != nil {
			return entry, err
		}
		// 保留 Redis 返回的分值字符串。不用 JSON 数字是因为 float64 会改写分值:
		// 1000000 往返成 1e+06, 长小数会被截断, 写回去就不是原来那个值了。
		pairs := make([]map[string]string, 0, len(flat)/2)
		for i := 0; i+1 < len(flat); i += 2 {
			pairs = append(pairs, map[string]string{"member": flat[i], "score": flat[i+1]})
		}
		entry.Data = pairs
	case "hash":
		flat, err := redis.Strings(client.Do("HGETALL", key))
		if err != nil {
			return entry, err
		}
		pairs := make([]map[string]string, 0, len(flat)/2)
		for i := 0; i+1 < len(flat); i += 2 {
			pairs = append(pairs, map[string]string{"field": flat[i], "value": flat[i+1]})
		}
		entry.Data = pairs
	case "stream":
		val, err := client.Do("XRANGE", key, "-", "+")
		if err != nil {
			return entry, err
		}
		entry.Data = streamEntries(val)
	default:
		// module 类型(JSON/RediSearch/...): 不猜结构, 明确告诉用户没法导出
		return entry, fmt.Errorf("暂不支持导出 %s 类型的 key: %s", typeStr, key)
	}
	return entry, nil
}

// streamEntries 把 XRANGE 的原始结果转成 [{id, fields:[f,v,f,v...]}]
func streamEntries(val interface{}) []map[string]interface{} {
	ret := make([]map[string]interface{}, 0)
	items, ok := val.([]interface{})
	if !ok {
		return ret
	}
	for _, v := range items {
		pair, ok := v.([]interface{})
		if !ok || len(pair) < 2 {
			continue
		}
		fields := []string{}
		if fv, ok := pair[1].([]interface{}); ok {
			for _, f := range fv {
				fields = append(fields, toString(f))
			}
		}
		ret = append(ret, map[string]interface{}{"id": toString(pair[0]), "fields": fields})
	}
	return ret
}

// normalizePattern 允许用户输入裸串: 不带通配符时按"包含"处理
func normalizePattern(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "*"
	}
	if !strings.ContainsAny(v, "*?[") {
		return "*" + v + "*"
	}
	return v
}

// RedisManagerExportKeys 导出一个 key、或在过滤条件下导出整个 DB。
// 只读操作: 不写任何数据, 也不需要只读模式放行。
func RedisManagerExportKeys(data RequestData) string {
	cfg, _ := GetServerCfg(data)
	index := getFromInterfaceOrFloat64ToInt(data["index"])
	key := str(data["key"])
	pattern := normalizePattern(str(data["filter"]))

	err := withConn(data, true, func(client redis.Conn) error {
		doc := newExportDocument(cfg.Ip+":"+cfg.Port, index, pattern)
		// 指定了 key 就只导这一个, 不看过滤条件
		if key != "" {
			entry, err := dumpKeyData(client, key)
			if err != nil {
				return err
			}
			if entry.Key != "" {
				doc.Keys = append(doc.Keys, entry)
			}
			doc.Count = len(doc.Keys)
			data["__export"] = doc
			return nil
		}
		keys, err := scanAllKeys(client, pattern)
		if err != nil {
			return err
		}
		if len(keys) > exportLimit {
			return fmt.Errorf("匹配到 %d 个 key, 超过单次导出上限 %d, 请缩小过滤条件", len(keys), exportLimit)
		}
		for _, k := range keys {
			entry, err := dumpKeyData(client, k)
			if err != nil {
				return err
			}
			if entry.Key == "" {
				doc.Missing = append(doc.Missing, k)
				continue
			}
			doc.Keys = append(doc.Keys, entry)
		}
		doc.Count = len(doc.Keys)
		data["__export"] = doc
		return nil
	})
	ThrowIf(err)
	doc, _ := data["__export"].(exportDocument)
	msg := fmt.Sprintf("已导出 %d 个 key", doc.Count)
	if len(doc.Missing) > 0 {
		msg += fmt.Sprintf(", %d 个 key 在导出过程中被删除", len(doc.Missing))
	}
	return JSON(ResponseData{SuccessCode, msg, doc})
}

// ---- 导入 ----

// previewItem 是导入预览里的一条: 描述这个 key 落到目标库会发生什么
type previewItem struct {
	Key      string `json:"key"`
	Type     string `json:"type"`
	Action   string `json:"action"` // create / overwrite / skip
	Reason   string `json:"reason,omitempty"`
	Existing string `json:"existing,omitempty"`
	Items    int    `json:"items"`
	TTL      int64  `json:"ttl"`
}

type importPreview struct {
	Create    int           `json:"create"`
	Overwrite int           `json:"overwrite"`
	Skip      int           `json:"skip"`
	Total     int           `json:"total"`
	TargetDB  int           `json:"targetDB"`
	Items     []previewItem `json:"items"`
}

// parseExportDocument 解析并校验导入内容。
// 前端直接把导出的 JSON 贴回来或上传文件, 两种都走这里。
func parseExportDocument(raw string) (exportDocument, error) {
	var doc exportDocument
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return doc, errors.New("导入内容为空")
	}
	if err := jsonUnmarshalStrict(raw, &doc); err != nil {
		return doc, errors.New("导入内容不是合法的导出 JSON: " + err.Error())
	}
	if doc.Format != "rdm-export" {
		return doc, errors.New("不认识的导入格式: " + doc.Format)
	}
	if doc.Version > exportFormatVersion {
		return doc, fmt.Errorf("导入文件版本 %d 高于当前支持的 %d, 请升级客户端", doc.Version, exportFormatVersion)
	}
	if len(doc.Keys) == 0 {
		return doc, errors.New("导入内容里没有 key")
	}
	for _, k := range doc.Keys {
		if strings.TrimSpace(k.Key) == "" {
			return doc, errors.New("导入内容里有 key 名为空")
		}
		if k.Type == "" {
			return doc, fmt.Errorf("key %s 缺少类型", k.Key)
		}
	}
	return doc, nil
}

// countEntryItems 统计一条导出的元素数量, 用于预览里给用户一个量级
func countEntryItems(entry exportEntry) int {
	if entry.Type == "string" {
		return 1
	}
	if v, ok := entry.Data.([]interface{}); ok {
		return len(v)
	}
	return 0
}

// buildImportPreview 只读探测: 目标库里已存在哪些 key, 是否会有类型冲突。
// 真正落库要等用户点确认 —— 覆盖是不可逆的, 必须先看清楚。
func buildImportPreview(client redis.Conn, doc exportDocument, targetDB int, overwrite bool) (importPreview, error) {
	preview := importPreview{Total: len(doc.Keys), TargetDB: targetDB, Items: make([]previewItem, 0, len(doc.Keys))}
	for _, entry := range doc.Keys {
		item := previewItem{
			Key: entry.Key, Type: entry.Type, TTL: entry.TTL,
			Items: countEntryItems(entry), Action: "create",
		}
		existType, err := redis.String(client.Do("TYPE", entry.Key))
		if err != nil {
			return preview, err
		}
		if existType == "none" {
			preview.Create++
			preview.Items = append(preview.Items, item)
			continue
		}
		item.Existing = existType
		if !overwrite {
			item.Action = "skip"
			item.Reason = "目标库已存在同名 key"
			preview.Skip++
			preview.Items = append(preview.Items, item)
			continue
		}
		item.Action = "overwrite"
		if existType != entry.Type {
			item.Reason = "类型将由 " + existType + " 变为 " + entry.Type + " (原内容会被丢弃)"
		} else {
			item.Reason = "内容将被整个替换"
		}
		preview.Overwrite++
		preview.Items = append(preview.Items, item)
	}
	return preview, nil
}

// redisManagerImportPreview 导入前的预览
func RedisManagerImportPreview(data RequestData) string {
	doc, err := parseExportDocument(str(data["content"]))
	ThrowIf(err)
	targetDB := getFromInterfaceOrFloat64ToInt(data["todb"])
	overwrite := str(data["overwrite"]) == "1" || str(data["overwrite"]) == "true"
	var preview importPreview
	// 注意不能把 err 直接交给 ThrowIf: preview 是 struct, err 为 nil 时
	// interface 里的类型仍然非 nil, ThrowIf 会把它当成"有错误"抛出去
	err = withConn(data, true, func(client redis.Conn) error {
		if _, serr := client.Do("SELECT", targetDB); serr != nil {
			return serr
		}
		p, perr := buildImportPreview(client, doc, targetDB, overwrite)
		preview = p
		return perr
	})
	if err != nil {
		return JSON(ResponseData{FailedCode, serverActionError("预览失败", err), nil})
	}
	return JSON(ResponseData{SuccessCode, "预览完成", preview})
}

// writeEntry 把一条导出数据写到当前连接, 替换已有同名 key。
// 先 DEL 再重建: HSET/ZADD/RPUSH 往旧数据上叠加会得到"合并"的结果, 和导出内容不一致。
func writeEntry(client redis.Conn, entry exportEntry) error {
	if _, err := client.Do("DEL", entry.Key); err != nil {
		return err
	}
	switch entry.Type {
	case "string":
		val := toString(entry.Data)
		if _, err := client.Do("SET", entry.Key, val); err != nil {
			return err
		}
	case "list":
		items, err := stringList(entry.Data)
		if err != nil {
			return err
		}
		if len(items) > 0 {
			args := make([]interface{}, 0, len(items)+1)
			args = append(args, entry.Key)
			for _, v := range items {
				args = append(args, v)
			}
			if _, err := client.Do("RPUSH", args...); err != nil {
				return err
			}
		}
	case "set":
		items, err := stringList(entry.Data)
		if err != nil {
			return err
		}
		if len(items) > 0 {
			args := make([]interface{}, 0, len(items)+1)
			args = append(args, entry.Key)
			for _, v := range items {
				args = append(args, v)
			}
			if _, err := client.Do("SADD", args...); err != nil {
				return err
			}
		}
	case "hash":
		pairs, err := pairMaps(entry.Data, "field")
		if err != nil {
			return err
		}
		if len(pairs) > 0 {
			args := make([]interface{}, 0, len(pairs)*2+1)
			args = append(args, entry.Key)
			for _, p := range pairs {
				args = append(args, p[0], p[1])
			}
			if _, err := client.Do("HSET", args...); err != nil {
				return err
			}
		}
	case "zset":
		pairs, err := pairMaps(entry.Data, "member")
		if err != nil {
			return err
		}
		for _, p := range pairs {
			score, err := strconv.ParseFloat(p[1], 64)
			if err != nil {
				return fmt.Errorf("zset 成员 %s 的分值 %q 不是数字", p[0], p[1])
			}
			if _, err := client.Do("ZADD", entry.Key, score, p[0]); err != nil {
				return err
			}
		}
	case "stream":
		streams, ok := entry.Data.([]interface{})
		if !ok {
			return fmt.Errorf("stream 数据格式不正确")
		}
		for _, v := range streams {
			m, ok := v.(map[string]interface{})
			if !ok {
				return fmt.Errorf("stream 数据格式不正确")
			}
			id := toString(m["id"])
			if id == "" {
				id = "*"
			}
			args := []interface{}{entry.Key, id}
			if fields, ok := m["fields"].([]interface{}); ok {
				for _, f := range fields {
					args = append(args, toString(f))
				}
			}
			if _, err := client.Do("XADD", args...); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("不支持的 key 类型: %s", entry.Type)
	}
	// TTL: -1 永不过期(刚 DEL 重建本来就没有 TTL), >0 才需要显式设置
	if entry.TTL > 0 {
		if _, err := client.Do("EXPIRE", entry.Key, entry.TTL); err != nil {
			return err
		}
	}
	return nil
}

func stringList(data interface{}) ([]string, error) {
	items, ok := data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("列表数据格式不正确")
	}
	ret := make([]string, 0, len(items))
	for _, v := range items {
		ret = append(ret, toString(v))
	}
	return ret, nil
}

// pairMaps 把 [{field,value}] / [{member,score}] 摊平成 [[k, v], ...]
// zset 的成员不能和 hash 共用 "value"(它本身就是分值列的字段名), 所以单独用 "member"
func pairMaps(data interface{}, firstKey string) ([][2]string, error) {
	items, ok := data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("键值对数据格式不正确")
	}
	ret := make([][2]string, 0, len(items))
	for _, v := range items {
		m, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("键值对数据格式不正确")
		}
		first := toString(m[firstKey])
		if first == "" {
			return nil, fmt.Errorf("键值对缺少 %s 字段", firstKey)
		}
		// 第二个字段: hash 是 value(字符串), zset 是 score(可能是 JSON 数字)
		second := toString(m["value"])
		if firstKey == "member" {
			second = numberText(m["score"])
			if second == "" {
				return nil, fmt.Errorf("zset 成员 %s 缺少 score 字段", first)
			}
		}
		ret = append(ret, [2]string{first, second})
	}
	return ret, nil
}

// RedisManagerImportKeys 把预览里确认过的 key 落库。
// 默认 skip 已存在的 key; overwrite=1 时覆盖。
func RedisManagerImportKeys(data RequestData) string {
	doc, err := parseExportDocument(str(data["content"]))
	ThrowIf(err)
	targetDB := getFromInterfaceOrFloat64ToInt(data["todb"])
	overwrite := str(data["overwrite"]) == "1" || str(data["overwrite"]) == "true"

	var created, replaced, skipped int
	var failures []string
	var skippedKeys []string
	var replacedKeys []string
	err = withConn(data, true, func(client redis.Conn) error {
		if _, err := client.Do("SELECT", targetDB); err != nil {
			return err
		}
		for _, entry := range doc.Keys {
			existType, err := redis.String(client.Do("TYPE", entry.Key))
			if err != nil {
				return err
			}
			if existType != "none" {
				if !overwrite {
					skipped++
					skippedKeys = append(skippedKeys, entry.Key)
					continue
				}
				replaced++
				replacedKeys = append(replacedKeys, entry.Key)
			}
			// 单条失败不能中断整批: 记录原因继续, 最后一次性告诉用户哪几条没进去
			if err := writeEntry(client, entry); err != nil {
				failures = append(failures, entry.Key+": "+err.Error())
				continue
			}
			if existType == "none" {
				created++
			}
		}
		return nil
	})
	ThrowIf(err)
	if len(failures) > 0 && created+replaced == 0 {
		ThrowIf(true, "导入失败: "+strings.Join(failures, "; "))
	}
	msg := fmt.Sprintf("导入完成: 新建 %d, 覆盖 %d, 跳过 %d", created, replaced, skipped)
	if len(failures) > 0 {
		msg += fmt.Sprintf(", 失败 %d", len(failures))
	}
	return JSON(ResponseData{SuccessCode, msg, RequestData{
		"created": created, "replaced": replaced, "skipped": skipped,
		"failures": failures, "skippedKeys": skippedKeys, "replacedKeys": replacedKeys,
	}})
}

// ---- Redis 原生 RDB 载荷 ----

// RedisManagerExportRDB 用 DUMP 导出原生序列化载荷, 返回 base64。
// 和 JSON 导出互补: JSON 可读可改, RDB 保持二进制语义(含所有编码细节),
// RESTORE 回来分毫不差。支持单个 key 或整库(受同一导出上限保护)。
func RedisManagerExportRDB(data RequestData) string {
	index := getFromInterfaceOrFloat64ToInt(data["index"])
	key := str(data["key"])
	pattern := normalizePattern(str(data["filter"]))
	var payloads []map[string]interface{}
	err := withConn(data, true, func(client redis.Conn) error {
		if _, err := client.Do("SELECT", index); err != nil {
			return err
		}
		targets := []string{}
		if key != "" {
			targets = append(targets, key)
		} else {
			keys, err := scanAllKeys(client, pattern)
			if err != nil {
				return err
			}
			if len(keys) > exportLimit {
				return fmt.Errorf("匹配到 %d 个 key, 超过单次导出上限 %d", len(keys), exportLimit)
			}
			targets = keys
		}
		for _, k := range targets {
			raw, err := redis.Bytes(client.Do("DUMP", k))
			if err == redis.ErrNil {
				continue // key 已经不在了
			}
			if err != nil {
				return err
			}
			ttl, _ := redis.Int64(client.Do("PTTL", k))
			// PTTL 为 -1(永不过期)/-2(不存在) 时 RESTORE 要的是 0
			if ttl < 0 {
				ttl = 0
			}
			payloads = append(payloads, map[string]interface{}{
				"key": k, "ttl": ttl, "payload": base64Std(raw),
			})
		}
		return nil
	})
	ThrowIf(err)
	if payloads == nil {
		payloads = []map[string]interface{}{}
	}
	return JSON(ResponseData{SuccessCode, fmt.Sprintf("已导出 %d 个 key 的原生载荷", len(payloads)), RequestData{
		"format": "rdm-rdb", "version": exportFormatVersion, "db": index,
		"count": len(payloads), "generatedAt": time.Now().Format(time.RFC3339),
		"keys": payloads,
	}})
}

// RedisManagerImportRDB 把 DUMP 载荷 RESTORE 回去。默认 REPLACE。
func RedisManagerImportRDB(data RequestData) string {
	targetDB := getFromInterfaceOrFloat64ToInt(data["todb"])
	replace := str(data["replace"]) != "0"
	var restored int
	var failures []string
	err := withConn(data, true, func(client redis.Conn) error {
		if _, err := client.Do("SELECT", targetDB); err != nil {
			return err
		}
		// 请求里是一个 { keys: [{key, ttl, payload}] } 的 JSON 字符串
		var doc struct {
			Keys []struct {
				Key     string `json:"key"`
				TTL     int64  `json:"ttl"`
				Payload string `json:"payload"`
			} `json:"keys"`
		}
		if err := jsonUnmarshalStrict(str(data["content"]), &doc); err != nil {
			return errors.New("导入内容不是合法的 RDB 导出 JSON: " + err.Error())
		}
		if len(doc.Keys) == 0 {
			return errors.New("导入内容里没有 key")
		}
		for _, item := range doc.Keys {
			raw, err := base64Decode(item.Payload)
			if err != nil {
				failures = append(failures, item.Key+": 载荷不是合法 base64")
				continue
			}
			args := []interface{}{item.Key, item.TTL, raw}
			if replace {
				args = append(args, "REPLACE")
			}
			// RESTORE 对已存在的 key 默认报 BUSYKEY, REPLACE 才覆盖
			if _, err := client.Do("RESTORE", args...); err != nil {
				failures = append(failures, item.Key+": "+err.Error())
				continue
			}
			restored++
		}
		return nil
	})
	ThrowIf(err)
	if restored == 0 && len(failures) > 0 {
		ThrowIf(true, "导入失败: "+strings.Join(failures, "; "))
	}
	msg := fmt.Sprintf("导入完成: 恢复 %d 个 key", restored)
	if len(failures) > 0 {
		msg += fmt.Sprintf(", 失败 %d", len(failures))
	}
	return JSON(ResponseData{SuccessCode, msg, RequestData{"restored": restored, "failures": failures}})
}

// ---- 小工具 ----

// jsonUnmarshalStrict 用 json 包解, 但额外的解码器设置集中在 helper 里, 方便统一行为
func jsonUnmarshalStrict(raw string, target interface{}) error {
	dec := jsonNewDecoder(bytes.NewReader([]byte(raw)))
	return dec.Decode(target)
}
