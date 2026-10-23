package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/xiusin/logger"
	"github.com/xiusin/rdm/server/handler"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  102400,
	WriteBufferSize: 102400,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	EnableCompression: true,
}

func RegisterRouter(mux *http.ServeMux) {
	var routes = map[string]handler.HandleFunc{
		"/redis/connection/test":          handler.RedisManagerConnectionTest,
		"/redis/connection/save":          handler.RedisManagerConfigSave,
		"/redis/connection/list":          handler.RedisManagerConnectionList,
		"/redis/connection/server":        handler.RedisManagerConnectionServer,
		"/redis/connection/removekey":     handler.RedisManagerRemoveKey,
		"/redis/connection/removerow":     handler.RedisManagerRemoveRow,
		"/redis/connection/updatekey":     handler.RedisManagerUpdateKey,
		"/redis/connection/addkey":        handler.RedisManagerAddKey,
		"/redis/connection/flushDB":       handler.RedisManagerFlushDB,
		"/redis/connection/remove":        handler.RedisManagerRemoveConnection,
		"/redis/connection/renameKey":     handler.RedisManagerRenameKey,
		"/redis/connection/moveKey":       handler.RedisManagerMoveKey,
		"/redis/connection/command":       handler.RedisManagerCommand,
		"/redis/connection/info":          handler.RedisManagerGetInfo,
		"/redis/connection/get-command":   handler.RedisManagerGetCommandList,
		"/redis/connection/dumpKey":       handler.RedisManagerExportKeys,
		"/redis/connection/exportRDB":     handler.RedisManagerExportRDB,
		"/redis/connection/importPreview": handler.RedisManagerImportPreview,
		"/redis/connection/importKeys":    handler.RedisManagerImportKeys,
		"/redis/connection/importRDB":     handler.RedisManagerImportRDB,
	}

	for route, handle := range routes {
		mux.HandleFunc(route, func(handle handler.HandleFunc) func(writer http.ResponseWriter, request *http.Request) {
			return func(writer http.ResponseWriter, request *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				defer func() {
					if err := recover(); err != nil {
						_, _ = writer.Write([]byte(handler.JSON(handler.ResponseData{Status: handler.FailedCode, Msg: panicText(err)})))
					}
				}()

				data := flatParams(requestParams(request))
				action := actionOf(request.URL.Path)
				// 只读模式必须在服务端守: 前端状态拦不住直接发的 POST
				if msg := guardReadonly(action, data); msg != "" {
					_, _ = writer.Write([]byte(handler.JSON(handler.ResponseData{Status: handler.FailedCode, Msg: msg})))
					return
				}
				_, _ = writer.Write([]byte(handle(data)))
			}
		}(handle))
	}

	mux.HandleFunc("/redis/connection/pubsub", func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error(err)
			}
		}()
		if request.Method == http.MethodPost {
			data := flatParams(requestParams(request))
			if msg := guardReadonly("pubsub", data); msg != "" {
				writer.Header().Set("Content-Type", "application/json")
				_, _ = writer.Write([]byte(handler.JSON(handler.ResponseData{Status: handler.FailedCode, Msg: msg})))
				return
			}
			_, _ = writer.Write([]byte(handler.RedisPubSub(data)))
			return
		}

		ws, err := upgrader.Upgrade(writer, request, nil)
		if err != nil {
			logger.Warningf("pubsub upgrade failed: %v", err)
			return
		}
		defer ws.Close()
		for {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				break
			}
			data := make(map[string]interface{})
			if err := json.Unmarshal(msg, &data); err != nil {
				continue
			}
			data["ws"] = ws
			// websocket 上发消息同样属于写操作, 只读连接不能借 ws 绕过去
			if result := handler.RedisPubSubGuarded(data, func() string {
				return guardReadonly("pubsub", data)
			}); result != "" {
				_ = ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
				_ = ws.WriteMessage(websocket.TextMessage, []byte(handler.JSON(handler.ResponseData{
					Status: handler.FailedCode, Msg: result,
				})))
			}
		}
	})
}

// panicText panic 的取值不一定是 error, 直接断言会在 recover 里二次 panic
func panicText(v interface{}) string {
	if err, ok := v.(error); ok {
		return err.Error()
	}
	return fmt.Sprint(v)
}
