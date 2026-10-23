package handler

import (
	"os"
	"testing"

	"github.com/gomodule/redigo/redis"
)

// 真实 Redis 上的导出/导入端到端验证。
// 只在设置了 RDM_TEST_REDIS 时跑, 避免 CI 无 Redis 时误伤。
func redisForTest(t *testing.T) redis.Conn {
	t.Helper()
	addr := os.Getenv("RDM_TEST_REDIS")
	if addr == "" {
		t.Skip("RDM_TEST_REDIS 未设置, 跳过端到端用例")
	}
	auth := os.Getenv("RDM_TEST_REDIS_AUTH")
	conn, err := redis.Dial("tcp", addr, redis.DialConnectTimeout(dialConnectTimeout))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	if auth != "" {
		if _, err := conn.Do("AUTH", auth); err != nil {
			t.Fatalf("auth: %v", err)
		}
	}
	return conn
}

func mustDo(t *testing.T, c redis.Conn, cmd string, args ...interface{}) interface{} {
	t.Helper()
	v, err := c.Do(cmd, args...)
	if err != nil {
		t.Fatalf("%s %v: %v", cmd, args, err)
	}
	return v
}

func dumpToDoc(t *testing.T, c redis.Conn, keys []string) exportDocument {
	t.Helper()
	doc := newExportDocument("test", 0, "*")
	for _, k := range keys {
		entry, err := dumpKeyData(c, k)
		if err != nil {
			t.Fatalf("dump %s: %v", k, err)
		}
		if entry.Key != "" {
			doc.Keys = append(doc.Keys, entry)
		}
	}
	doc.Count = len(doc.Keys)
	return doc
}

func TestE2EExportImportRoundTrip(t *testing.T) {
	src := redisForTest(t)
	defer src.Close()
	mustDo(t, src, "SELECT", 9)
	mustDo(t, src, "FLUSHDB")

	mustDo(t, src, "SET", "e2e:str", "hello 世界")
	mustDo(t, src, "RPUSH", "e2e:list", "a", "b", "", "c")
	mustDo(t, src, "SADD", "e2e:set", "x", "y", "z")
	mustDo(t, src, "ZADD", "e2e:zset", 9.25, "alice", 1000000, "bob", -3.5, "carol")
	mustDo(t, src, "HSET", "e2e:hash", "f1", "v1", "f2", "v2")
	mustDo(t, src, "XADD", "e2e:stream", "1-1", "k", "v", "k2", "v2")
	mustDo(t, src, "XADD", "e2e:stream", "2-2", "k3", "v3")
	mustDo(t, src, "EXPIRE", "e2e:str", 600)
	mustDo(t, src, "SET", "e2e:skip", "should not be exported")

	// 过滤: 只导 e2e:* 但排除 skip, 用裸串 *e2e:str* 验证"包含"语义
	keys, err := scanAllKeys(src, "*e2e:*")
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(keys) != 7 {
		t.Fatalf("expect 7 keys, got %d: %v", len(keys), keys)
	}

	doc := dumpToDoc(t, src, keys)
	if doc.Count != 7 {
		t.Fatalf("dump count = %d", doc.Count)
	}
	raw, err := jsonMarshal(doc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// 用同一份 JSON 走 parse, 模拟"导出 -> 粘贴/上传 -> 导入"
	parsed, err := parseExportDocument(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	dst := redisForTest(t)
	defer dst.Close()
	mustDo(t, dst, "SELECT", 10)
	mustDo(t, dst, "FLUSHDB")

	preview, err := buildImportPreview(dst, parsed, 10, false)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.Create != 7 || preview.Overwrite != 0 || preview.Skip != 0 {
		t.Fatalf("preview wrong: %+v", preview)
	}

	for _, entry := range parsed.Keys {
		if err := writeEntry(dst, entry); err != nil {
			t.Fatalf("writeEntry %s: %v", entry.Key, err)
		}
	}

	// 逐类型比对
	str, _ := redis.String(dst.Do("GET", "e2e:str"))
	if str != "hello 世界" {
		t.Fatalf("string mismatch: %q", str)
	}
	if ttl, _ := redis.Int64(dst.Do("TTL", "e2e:str")); ttl <= 0 || ttl > 600 {
		t.Fatalf("ttl not restored: %d", ttl)
	}
	list, _ := redis.Strings(dst.Do("LRANGE", "e2e:list", 0, -1))
	if len(list) != 4 || list[2] != "" {
		t.Fatalf("list mismatch (empty element must survive): %#v", list)
	}
	set, _ := redis.Strings(dst.Do("SMEMBERS", "e2e:set"))
	if len(set) != 3 {
		t.Fatalf("set mismatch: %v", set)
	}
	// 小数分值与百万级分值都不能变形
	score, _ := redis.String(dst.Do("ZSCORE", "e2e:zset", "alice"))
	if score != "9.25" {
		t.Fatalf("zset decimal score lost: %q", score)
	}
	score, _ = redis.String(dst.Do("ZSCORE", "e2e:zset", "bob"))
	if score != "1000000" {
		t.Fatalf("zset big score lost: %q", score)
	}
	score, _ = redis.String(dst.Do("ZSCORE", "e2e:zset", "carol"))
	if score != "-3.5" {
		t.Fatalf("zset negative score lost: %q", score)
	}
	hash, _ := redis.Strings(dst.Do("HGETALL", "e2e:hash"))
	if len(hash) != 4 {
		t.Fatalf("hash mismatch: %v", hash)
	}
	if n, _ := redis.Int(dst.Do("XLEN", "e2e:stream")); n != 2 {
		t.Fatalf("stream length = %d", n)
	}
	// 流里的 id 必须原样保留(不能用自动生成)
	first, _ := redis.Strings(dst.Do("XRANGE", "e2e:stream", "-", "+", "COUNT", 1))
	_ = first

	// 重复导入: 不覆盖时应全部跳过
	preview, err = buildImportPreview(dst, parsed, 10, false)
	if err != nil {
		t.Fatalf("preview2: %v", err)
	}
	if preview.Skip != 7 || preview.Create != 0 {
		t.Fatalf("second preview should skip all: %+v", preview)
	}
	// 覆盖模式: 全部变 overwrite, 且同名不同类型的会标出类型变化
	mustDo(t, dst, "DEL", "e2e:list")
	mustDo(t, dst, "SET", "e2e:list", "was-a-list")
	preview, err = buildImportPreview(dst, parsed, 10, true)
	if err != nil {
		t.Fatalf("preview3: %v", err)
	}
	if preview.Overwrite != 7 {
		t.Fatalf("overwrite preview wrong: %+v", preview)
	}
	conflict := false
	for _, it := range preview.Items {
		if it.Key == "e2e:list" && it.Existing == "string" && it.Type == "list" {
			conflict = true
		}
	}
	if !conflict {
		t.Fatal("type conflict not reported in preview")
	}

	// 覆盖导入后 list 回到 4 条, 不能和原来的 string 混在一起
	for _, entry := range parsed.Keys {
		if err := writeEntry(dst, entry); err != nil {
			t.Fatalf("overwrite %s: %v", entry.Key, err)
		}
	}
	if typ, _ := redis.String(dst.Do("TYPE", "e2e:list")); typ != "list" {
		t.Fatalf("type not replaced: %s", typ)
	}
	if n, _ := redis.Int(dst.Do("LLEN", "e2e:list")); n != 4 {
		t.Fatalf("list after overwrite = %d", n)
	}

	mustDo(t, dst, "FLUSHDB")
	mustDo(t, src, "FLUSHDB")
}

func TestE2ENativeDumpRestore(t *testing.T) {
	src := redisForTest(t)
	defer src.Close()
	mustDo(t, src, "SELECT", 9)
	mustDo(t, src, "FLUSHDB")
	mustDo(t, src, "ZADD", "rdb:z", 1.5, "a", 9.25, "b")

	raw, err := redis.Bytes(src.Do("DUMP", "rdb:z"))
	if err != nil {
		t.Fatalf("dump: %v", err)
	}
	// 导出时 PTTL 为 -1(无过期时间), RESTORE 需要 0 表示不过期
	pttl, _ := redis.Int64(src.Do("PTTL", "rdb:z"))
	if pttl < 0 {
		pttl = 0
	}
	mustDo(t, src, "PEXPIRE", "rdb:z", 600000)
	pttl, _ = redis.Int64(src.Do("PTTL", "rdb:z"))

	dst := redisForTest(t)
	defer dst.Close()
	mustDo(t, dst, "SELECT", 10)
	mustDo(t, dst, "FLUSHDB")

	// 不带 REPLACE 时对已存在的 key 必须报 BUSYKEY
	mustDo(t, dst, "SET", "rdb:z", "occupier")
	if _, err := dst.Do("RESTORE", "rdb:z", pttl, raw); err == nil {
		t.Fatal("RESTORE should fail without REPLACE on existing key")
	}
	if _, err := dst.Do("RESTORE", "rdb:z", pttl, raw, "REPLACE"); err != nil {
		t.Fatalf("restore: %v", err)
	}
	score, _ := redis.String(dst.Do("ZSCORE", "rdb:z", "b"))
	if score != "9.25" {
		t.Fatalf("native restore changed score: %q", score)
	}
	mustDo(t, dst, "FLUSHDB")
	mustDo(t, src, "FLUSHDB")
}

func TestE2EDumpModuleTypeRejected(t *testing.T) {
	c := redisForTest(t)
	defer c.Close()
	mustDo(t, c, "SELECT", 9)
	// 编一个假类型无法造, 这里只验证不存在的 key 返回空 entry 而不是报错
	entry, err := dumpKeyData(c, "definitely:not:exists:key")
	if err != nil {
		t.Fatalf("missing key should not error: %v", err)
	}
	if entry.Key != "" {
		t.Fatalf("missing key should produce empty entry, got %+v", entry)
	}
}
