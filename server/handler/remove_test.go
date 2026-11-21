package handler

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gomodule/redigo/redis"
)

func TestRemoveConnectionClosesRuntimeObjects(t *testing.T) {
	oldFile := ConnectionFile
	ConnectionFile = filepath.Join(t.TempDir(), "connections.db")
	defer func() { ConnectionFile = oldFile }()

	oldList := connectionList
	defer func() { connectionList = oldList }()
	connectionList = []connection{{ID: 77, Title: "to-delete", Ip: "127.0.0.1", Port: "6379"}}

	redisPoolsMu.Lock()
	oldPools := redisPools
	redisPools = map[int64]*redis.Pool{77: {Dial: func() (redis.Conn, error) { return &fakeConn{}, nil }}}
	redisPoolsMu.Unlock()
	defer func() {
		redisPoolsMu.Lock()
		redisPools = oldPools
		redisPoolsMu.Unlock()
	}()

	cli := &fakeConn{}
	cliClients.Lock()
	oldClients := cliClients.conns
	cliClients.conns = map[string]redis.Conn{"77": cli}
	cliClients.Unlock()
	defer func() {
		cliClients.Lock()
		cliClients.conns = oldClients
		cliClients.Unlock()
	}()

	res := RedisManagerRemoveConnection(RequestData{"id": float64(77)})
	if !strings.Contains(res, "\"status\":200") {
		t.Fatalf("remove should succeed, got %s", res)
	}
	redisPoolsMu.Lock()
	_, poolStillThere := redisPools[77]
	redisPoolsMu.Unlock()
	if poolStillThere {
		t.Fatal("redis pool should be removed")
	}
	if !cli.closed {
		t.Fatal("cli connection should be closed")
	}
	cliClients.Lock()
	_, cliStillThere := cliClients.conns["77"]
	cliClients.Unlock()
	if cliStillThere {
		t.Fatal("cli connection should be removed")
	}
	if len(connectionList) != 0 {
		t.Fatalf("connection should be removed from config, got %v", connectionList)
	}
}
