package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xiusin/rdm/server/handler"
)

func TestGuardReadonly(t *testing.T) {
	// 没有 id 的请求(新建连接)不归属任何连接, 放行
	if msg := guardReadonly("save", map[string]interface{}{}); msg != "" {
		t.Fatalf("save without id should pass, got %q", msg)
	}
	// 读动作永远放行
	if msg := guardReadonly("server", map[string]interface{}{"id": "1"}); msg != "" {
		t.Fatalf("server should pass, got %q", msg)
	}
}

func TestAPITokenMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	// 未配置令牌时不启用
	if got := APITokenMiddleware("", next); got == nil {
		t.Fatal("empty token should pass through")
	}

	h := APITokenMiddleware("s3cret", next)

	cases := []struct {
		name   string
		header string
		query  string
		want   int
	}{
		{"missing", "", "", http.StatusUnauthorized},
		{"wrong", "nope", "", http.StatusUnauthorized},
		{"header", "s3cret", "", http.StatusOK},
		{"query", "", "api_token=s3cret", http.StatusOK},
	}
	for _, c := range cases {
		url := "/redis/connection/server"
		if c.query != "" {
			url += "?" + c.query
		}
		req := httptest.NewRequest(http.MethodPost, url, nil)
		if c.header != "" {
			req.Header.Set("X-RDM-Token", c.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Fatalf("%s: status = %d want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestActionOf(t *testing.T) {
	if got := actionOf("/redis/connection/flushDB"); got != "flushDB" {
		t.Fatalf("actionOf = %q", got)
	}
}

func TestFlatParams(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader("id=7&index=2"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	data := flatParams(requestParams(req))
	if data["id"] != "7" || data["index"] != "2" {
		t.Fatalf("flatParams = %v", data)
	}
	_ = handler.SuccessCode
}
