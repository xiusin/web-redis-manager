package router

import (
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"

	"github.com/xiusin/rdm/server/handler"
)

// readonlyGuard 在服务端兜住只读模式。
//
// 之前 readonly 只存在于前端状态里, 任何人对着 /redis/connection/* 发 POST 都能
// FLUSHDB —— 只读模式形同虚设。这里在路由层按连接配置强制校验,
// WS 和 HTTP 两条入口都过这一关。
var readonlyActions = map[string]struct{}{
	"removekey": {}, "removerow": {}, "updatekey": {}, "addkey": {},
	"flushDB": {}, "renameKey": {}, "command": {}, "moveKey": {}, "pubsub": {},
	// 连接配置本身也是写操作: 能改连接就能绕过只读去连别的库。
	// remove 不在此列: 删除已保存的连接只是管理动作, 不会写 Redis,
	// 只读连接也应该能被删掉。
	"save": {},
	// 导入会写目标库; 导出只读, 不在这里拦
	"importKeys": {}, "importRDB": {},
}

// guardReadonly 返回错误信息, 空字符串表示放行
func guardReadonly(action string, data map[string]interface{}) string {
	if _, need := readonlyActions[action]; !need {
		return ""
	}
	// 没有 id 的请求(新建连接/命令行工具)不归属任何连接, 放行
	if data["id"] == nil {
		return ""
	}
	cfg, err := handler.GetServerCfg(data)
	if err != nil {
		// 取不到配置时不拦: 让真正的 handler 报出准确原因
		return ""
	}
	if !cfg.Readonly {
		return ""
	}
	// command 允许只读类命令, 具体由 handler 判定
	if action == "command" {
		return handler.CheckReadonlyCommand(data)
	}
	return "当前连接是只读模式, 不允许执行写操作"
}

// APITokenMiddleware 可选的接口令牌校验。
// 开启 basic auth 或 -api-token 之后, 任何能访问端口的人都不能再直接 POST 改数据。
// 令牌通过请求头 X-RDM-Token 或 api_token 查询参数传递。
func APITokenMiddleware(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	want := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-RDM-Token")
		if got == "" {
			got = r.URL.Query().Get("api_token")
		}
		if got == "" {
			got = r.PostFormValue("api_token")
		}
		// 常量时间比较, 避免按字节泄露令牌前缀
		if subtle.ConstantTimeCompare([]byte(got), want) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(handler.JSON(handler.ResponseData{
				Status: http.StatusUnauthorized,
				Msg:    "缺少或无效的 API 令牌, 请在请求头 X-RDM-Token 中携带",
			})))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requestParams 把请求参数摊平成 map, POST 取表单, GET 取 query
func requestParams(request *http.Request) url.Values {
	if request.Method == http.MethodPost {
		_ = request.ParseForm()
		if len(request.PostForm) > 0 {
			return request.PostForm
		}
	}
	return request.URL.Query()
}

// flatParams 同名参数取第一个, 与旧实现保持一致
func flatParams(values url.Values) map[string]interface{} {
	data := make(map[string]interface{}, len(values))
	for param, vals := range values {
		if len(vals) > 0 {
			data[param] = vals[0]
		} else {
			data[param] = nil
		}
	}
	return data
}

// actionOf 从路径里取出动作名: /redis/connection/flushDB -> flushDB
func actionOf(path string) string {
	return strings.Replace(path, "/redis/connection/", "", 1)
}

// maxImportBody 限制导入内容大小: 导出的 JSON 可能很大, 但也不能无限,
// 否则一次请求就能把服务端内存吃干净
const maxImportBody = 32 << 20 // 32MB
