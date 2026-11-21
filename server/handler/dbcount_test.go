package handler

import (
	"strings"
	"testing"

	"github.com/gomodule/redigo/redis"
)

// fakeConn 只回放预设的回复, 用来验证 dblist 的取数路径
type fakeConn struct {
	replies map[string]interface{}
	errs    map[string]error
	issued  []string
	closed  bool
}

func (f *fakeConn) Close() error {
	f.closed = true
	return nil
}

func (f *fakeConn) Err() error { return nil }

func (f *fakeConn) Do(command string, args ...interface{}) (interface{}, error) {
	f.issued = append(f.issued, command)
	if err, ok := f.errs[command]; ok {
		return nil, err
	}
	if reply, ok := f.replies[command]; ok {
		return reply, nil
	}
	return nil, redis.ErrNil
}

func (f *fakeConn) Send(string, ...interface{}) error { return nil }

func (f *fakeConn) Flush() error { return nil }

func (f *fakeConn) Receive() (interface{}, error) { return nil, nil }

func TestDbKeyCountsUsesInfo(t *testing.T) {
	// INFO Keyspace 可用时, 必须一次拿全, 不能再逐个 SELECT + DBSIZE
	conn := &fakeConn{replies: map[string]interface{}{
		"CONFIG": []byte("databases\r\n32\r\n"),
		"INFO": "db0:keys=120,expires=3,avg_ttl=0\r\n" +
			"db3:keys=7,expires=0,avg_ttl=0\r\n" +
			"db5:keys=1,expires=0,avg_ttl=0\r\n",
	}}
	conn.replies["CONFIG"] = []interface{}{[]byte("databases"), []byte("32")}

	counts, err := dbKeyCounts(conn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(counts) != 32 {
		t.Fatalf("db count should follow databases config, got %d", len(counts))
	}
	if counts[0] != 120 || counts[3] != 7 || counts[5] != 1 || counts[1] != 0 {
		t.Fatalf("unexpected counts: %v", counts)
	}
	for _, issued := range conn.issued {
		if issued == "SELECT" || issued == "DBSIZE" {
			t.Fatalf("INFO path should not issue %s, issued=%v", issued, conn.issued)
		}
	}
}

func TestDbKeyCountsFallsBackToDBSize(t *testing.T) {
	// INFO 被禁用(托管实例常见)时退回老路径, 并且不能把游标留在最后一个库
	conn := &fakeConn{replies: map[string]interface{}{
		"CONFIG": []interface{}{[]byte("databases"), []byte("4")},
		"DBSIZE": int64(3),
		"SELECT": []byte("OK"),
	}}
	counts, err := dbKeyCounts(conn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(counts) != 4 {
		t.Fatalf("expect 4 dbs, got %v", counts)
	}
	for i, v := range counts {
		if v != 3 {
			t.Fatalf("db%d should be 3, got %v", i, counts)
		}
	}
	if len(conn.issued) == 0 || conn.issued[len(conn.issued)-1] != "SELECT" {
		t.Fatalf("cursor should be reset to db0 at the end, issued=%v", conn.issued)
	}
}

func TestDbKeyCountsPropagatesAuthError(t *testing.T) {
	// 密码错误时 INFO 返回 WRONGPASS, 必须向上抛: 否则 dblist 会回 200 + 16 个空库,
	// 用户点进 DB 才看到"切换数据库失败"
	authErr := redis.Error("WRONGPASS invalid username-password pair or user is disabled.")
	conn := &fakeConn{
		replies: map[string]interface{}{
			"CONFIG": []interface{}{[]byte("databases"), []byte("16")},
		},
		errs: map[string]error{"INFO": authErr},
	}
	_, err := dbKeyCounts(conn)
	if err == nil {
		t.Fatal("auth error should be propagated")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "wrongpass") {
		t.Fatalf("unexpected error: %v", err)
	}
}
