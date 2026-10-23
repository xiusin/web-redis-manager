package handler

import (
	"errors"
	"testing"

	"github.com/gomodule/redigo/redis"
)

func TestIsConnLevelError(t *testing.T) {
	// 服务端返回的命令错误, 连接是好的, 不该丢弃重试
	if isConnLevelError(redis.Error("WRONGTYPE Operation against a key holding the wrong kind of value")) {
		t.Fatal("command error should not be treated as broken conn")
	}
	if isConnLevelError(redis.ErrNil) {
		t.Fatal("ErrNil should not be treated as broken conn")
	}
	// 超时/连接已关: 必须重建连接
	if !isConnLevelError(errors.New("read tcp: i/o timeout")) {
		t.Fatal("timeout should be treated as broken conn")
	}
	if !isConnLevelError(errors.New("use of closed network connection")) {
		t.Fatal("closed conn should be treated as broken conn")
	}
	if isConnLevelError(nil) {
		t.Fatal("nil is not an error")
	}
}

func TestServerActionError(t *testing.T) {
	msg := serverActionError("读取失败", errors.New("read tcp 127.0.0.1:6379: i/o timeout"))
	if !contains(msg, "超时") {
		t.Fatalf("timeout message should mention 超时, got %q", msg)
	}
	// 超时不能再写成"连接已断开", 否则用户以为服务挂了
	if contains(msg, "连接已断开") {
		t.Fatalf("timeout should not be reported as disconnected: %q", msg)
	}
	msg = serverActionError("读取失败", errors.New("dial tcp 127.0.0.1:6379: connect: connection refused"))
	if !contains(msg, "连接已断开") {
		t.Fatalf("refused should be reported as disconnected, got %q", msg)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

func TestReadonlyCommand(t *testing.T) {
	allowed := []interface{}{[]interface{}{"GET", "k"}, "INFO", `CONFIG GET databases`}
	for _, v := range allowed {
		if msg := CheckReadonlyCommand(RequestData{"command": v}); msg != "" {
			t.Fatalf("command %v should be allowed in readonly mode, got %q", v, msg)
		}
	}
	denied := []interface{}{[]interface{}{"SET", "k", "v"}, "flushdb", `DEL k`, `RENAME a b`}
	for _, v := range denied {
		if msg := CheckReadonlyCommand(RequestData{"command": v}); msg == "" {
			t.Fatalf("command %v should be denied in readonly mode", v)
		}
	}
}

func TestCountStepAndPairsMode(t *testing.T) {
	if !pairsMode("HSCAN") || !pairsMode("ZSCAN") || pairsMode("SSCAN") {
		t.Fatal("pairsMode wrong")
	}
	if countStep(true) != 2 || countStep(false) != 1 {
		t.Fatal("countStep wrong")
	}
}
