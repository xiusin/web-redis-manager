package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/basicauth"
	"github.com/rs/cors"
	"github.com/xiusin/rdm/server/handler"
	"github.com/xiusin/rdm/server/router"
	"github.com/xiusin/rdm/server/windows"
)

var (
	mux           = http.NewServeMux()
	basicAuthName string
	basicAuthPass string
	apiToken      string
	port          = ":8787"
)

//go:embed resources
var embedFiles embed.FS

func init() {
	handler.ConnectionFile = windows.GetStorePath("rdm.db")
	router.RegisterRouter(mux)
}

func main() {
	isDebug := strings.Contains(os.Args[0], "build")
	flag.StringVar(&basicAuthName, "username", "admin", "basicAuth 名称")
	flag.StringVar(&basicAuthPass, "password", "", "basicAuth 验证密码")
	// 不填就不启用, 保持原有的无鉴权用法不变; 一旦设置, 所有 /redis 接口都要求带上令牌
	flag.StringVar(&apiToken, "api-token", os.Getenv("RDM_API_TOKEN"), "接口令牌, 用于保护 /redis/* 接口(也可用环境变量 RDM_API_TOKEN)")
	flag.Parse()

	appAssets, err := fs.Sub(embedFiles, "resources/app")
	if err != nil {
		panic(err)
	}

	mux.Handle("/", http.FileServer(http.FS(appAssets)))

	// 令牌校验放在 CORS 之后: 预检请求不该被拦, 真正的 POST 才会走到这里
	_handler := cors.Default().Handler(router.APITokenMiddleware(apiToken, mux))
	var hasAuth = len(basicAuthName) > 0 && len(basicAuthPass) > 0
	if hasAuth {
		_handler = basicauth.Default(map[string]string{basicAuthName: basicAuthPass})(_handler)
	}

	if !isDebug {
		go func() { _ = http.ListenAndServe(port, _handler) }()
		time.Sleep(time.Millisecond * 100)
		portInt, _ := strconv.Atoi(strings.Trim(port, ":"))
		windows.InitWebview(fmt.Sprintf("http://localhost:%d/#/", portInt))
	} else {
		fmt.Printf("> service listening on: \033[32mhttp://0.0.0.0:%s/ \033[0m\n", strings.Trim(port, ":"))
		fmt.Println("> \033[43;35missue: https://github.com/xiusin/web-redis-manager/issues\033[0m")
		if hasAuth {
			fmt.Println(`> 账号: ` + basicAuthName + ` 密码: ` + basicAuthPass)
		}
		if apiToken != "" {
			fmt.Println(`> 已启用接口令牌(请求头 X-RDM-Token)`)
		}
		_ = http.ListenAndServe(port, _handler)
	}

}
