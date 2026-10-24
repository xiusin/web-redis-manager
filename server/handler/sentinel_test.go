package handler

import (
	"net"
	"testing"
)

func TestConnectionAddr(t *testing.T) {
	cases := []struct {
		name string
		conn connection
		want string
	}{
		{"普通地址", connection{Ip: "127.0.0.1", Port: "6379"}, "127.0.0.1:6379"},
		{"端口缺失", connection{Ip: "127.0.0.1"}, "127.0.0.1:6379"},
		{"ip 里自带端口", connection{Ip: "127.0.0.1:6380", Port: "6379"}, "127.0.0.1:6380"},
		{"ipv6", connection{Ip: "::1", Port: "6379"}, "[::1]:6379"},
	}
	for _, c := range cases {
		if got := c.conn.Addr(); got != c.want {
			t.Fatalf("%s: Addr() = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSentinelAddrList(t *testing.T) {
	c := connection{
		Mode:      "sentinel",
		Sentinels: "10.0.0.1, 10.0.0.2:26380;redis://10.0.0.3:26379/0 ， 10.0.0.1",
	}
	got := c.sentinelAddrList()
	want := []string{"10.0.0.1:26379", "10.0.0.2:26380", "10.0.0.3:26379"}
	if len(got) != len(want) {
		t.Fatalf("sentinelAddrList() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sentinelAddrList() = %v, want %v", got, want)
		}
	}
	// 顺序必须保留: 同机房哨兵排前面, 不该被排序打乱
	if got[0] != "10.0.0.1:26379" {
		t.Fatalf("order not preserved: %v", got)
	}
}

func TestSentinelMasterNameFallback(t *testing.T) {
	// 老写法: 只填了主库名, 没填 ip
	c := connection{Mode: "sentinel", Ip: "mymaster", Sentinels: "10.0.0.1:26379"}
	if c.sentinelMasterName() != "mymaster" {
		t.Fatalf("master name fallback failed: %q", c.sentinelMasterName())
	}
	c.MasterName = " other "
	if c.sentinelMasterName() != "other" {
		t.Fatalf("explicit master name not trimmed: %q", c.sentinelMasterName())
	}
}

func TestSentinelValidate(t *testing.T) {
	base := connection{Title: "t", Mode: "sentinel"}

	bad := []connection{
		{Title: "", Mode: "sentinel", Ip: "mymaster"},
		{Title: "t", Mode: "sentinel"},                              // 没有哨兵地址
		{Title: "t", Mode: "sentinel", Sentinels: "10.0.0.1:26379"}, // 没有主库名
		{Title: "t", Mode: "standalone"},                            // 单机没有地址
	}
	for _, c := range bad {
		if err := c.validate(); err == nil {
			t.Fatalf("validate() should fail: %+v", c)
		}
	}

	ok := base
	ok.Ip = "mymaster"
	ok.Sentinels = "10.0.0.1"
	if err := ok.validate(); err != nil {
		t.Fatalf("validate() = %v, want nil", err)
	}
	// 单机只要求地址
	if err := (connection{Title: "t", Ip: "127.0.0.1", Port: "6379"}).validate(); err != nil {
		t.Fatalf("standalone validate() = %v, want nil", err)
	}
}

func TestConnectionIdentity(t *testing.T) {
	a := connection{Mode: "sentinel", Ip: "mymaster", Sentinels: "10.0.0.1,10.0.0.2"}
	// 顺序不同、写法不同的同一条拓扑, 应当判成同一个连接
	b := connection{Mode: "sentinel", MasterName: "mymaster", Sentinels: "10.0.0.2:26379;10.0.0.1:26379"}
	if a.identity() != b.identity() {
		t.Fatalf("identity mismatch: %q vs %q", a.identity(), b.identity())
	}
	c := connection{Mode: "sentinel", Ip: "mymaster", Sentinels: "10.0.0.3"}
	if a.identity() == c.identity() {
		t.Fatal("different sentinel list should not share identity")
	}

	s1 := connection{Ip: "127.0.0.1", Port: "6379"}
	s2 := connection{Ip: " 127.0.0.1 ", Port: "6379"}
	if s1.identity() != s2.identity() {
		t.Fatal("standalone identity should be normalized")
	}
	// 单机连接和哨兵连接即使 master 名一样也不能判重
	if (connection{Ip: "127.0.0.1", Port: "26379"}).identity() ==
		(connection{Mode: "sentinel", Ip: "127.0.0.1", Sentinels: "127.0.0.1:26379"}).identity() {
		t.Fatal("standalone and sentinel must not collide")
	}
}

func TestUseSentinel(t *testing.T) {
	if (connection{}).useSentinel() {
		t.Fatal("empty mode should be standalone")
	}
	if (connection{Mode: "Standalone"}).useSentinel() {
		t.Fatal("standalone must not be treated as sentinel")
	}
	if !(connection{Mode: "SENTINEL"}).useSentinel() {
		t.Fatal("mode should be case-insensitive")
	}
}

func TestNormalizeSentinelAddr(t *testing.T) {
	cases := map[string]string{
		"10.0.0.1":                   "10.0.0.1:26379",
		"10.0.0.1:26380":             "10.0.0.1:26380",
		" redis://10.0.0.1:26379/2 ": "10.0.0.1:26379",
		"[::1]:26379":                "[::1]:26379",
		"":                           "",
	}
	for in, want := range cases {
		if got := normalizeSentinelAddr(in); got != want {
			t.Fatalf("normalizeSentinelAddr(%q) = %q, want %q", in, got, want)
		}
	}
	if _, _, err := net.SplitHostPort(normalizeSentinelAddr("10.0.0.1")); err != nil {
		t.Fatal("normalized addr must be splittable")
	}
}

func TestForgetSentinelRoute(t *testing.T) {
	c := connection{Mode: "sentinel", Ip: "mymaster", Sentinels: "10.0.0.1"}
	sentinelMu.Lock()
	sentinelAddrs[c.sentinelKey()] = sentinelRoute{Addr: "10.0.0.9:6379"}
	sentinelMu.Unlock()

	forgetSentinelRoute(c)
	sentinelMu.Lock()
	_, ok := sentinelAddrs[c.sentinelKey()]
	sentinelMu.Unlock()
	if ok {
		t.Fatal("cached master addr should be dropped")
	}
}

// 切换路径的关键不是"能重试", 而是"重试前先把池子和主库地址缓存丢掉"。
// 少了这一步, 池子的 Dial 闭包会一直往已被关掉的旧主库拨 ——
// 现象是"第一笔失败, 第二笔又好了"。
func TestDropRedisPoolDropsSentinelRoute(t *testing.T) {
	oldList := connectionList
	defer func() { connectionList = oldList }()

	cfg := connection{ID: 99001, Title: "t", Mode: "sentinel", MasterName: "mm", Sentinels: "10.0.0.1:26379"}
	connectionList = []connection{cfg}

	sentinelMu.Lock()
	sentinelAddrs[cfg.sentinelKey()] = sentinelRoute{Addr: "10.0.0.9:6379"}
	sentinelMu.Unlock()

	dropRedisPool(RequestData{"id": float64(99001)})

	sentinelMu.Lock()
	_, ok := sentinelAddrs[cfg.sentinelKey()]
	sentinelMu.Unlock()
	if ok {
		t.Fatal("dropRedisPool should forget cached master addr for sentinel connections")
	}
}

// 单机连接不应该因为重试就把主库缓存也清掉(它压根没有)
func TestDropRedisPoolUnknownConnIsSafe(t *testing.T) {
	dropRedisPool(RequestData{"id": float64(-1)})
}
