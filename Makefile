# Web Redis Manager
# 前端构建产物写入 server/resources/app，再由 go:embed 打进后端二进制。
# 用法: make help

SHELL := /bin/sh
.DEFAULT_GOAL := help

# ---------- 可覆盖变量 ----------
GO           ?= go
PKG_MANAGER  ?= npm
DIST         ?= dist
BIN          ?= rdm$(if $(filter windows,$(shell $(GO) env GOOS)),.exe,)
LDFLAGS      ?= -s -w
INSTALL_ARGS ?= --no-audit --no-fund --legacy-peer-deps --ignore-scripts --no-package-lock
CGO_ENABLED  ?= 1
ARGS         ?=
# Windows 资源 note_windows.syso 的重定位类型不被 Go 1.25+ 内部链接器支持,
# 交叉编译 Windows 时固定使用 go.mod 声明的 1.24 工具链(首次会自动下载)。
WIN_TOOLCHAIN ?= go1.24.0

FRONTEND_DIR   := frontend
SERVER_DIR     := server
APP_DIR        := $(SERVER_DIR)/resources/app
FRONTEND_STAMP := $(APP_DIR)/index.html
NODE_MODULES   := $(FRONTEND_DIR)/node_modules
FRONTEND_SOURCES := $(shell find $(FRONTEND_DIR)/src $(FRONTEND_DIR)/build $(FRONTEND_DIR)/config -type f 2>/dev/null) \
                    $(FRONTEND_DIR)/package.json $(FRONTEND_DIR)/index.html

# ---------- 依赖 ----------
.PHONY: deps
deps: $(NODE_MODULES) ## 安装前端依赖并下载 Go 模块
	cd $(SERVER_DIR) && $(GO) mod download

$(NODE_MODULES): $(FRONTEND_DIR)/package.json
	cd $(FRONTEND_DIR) && $(PKG_MANAGER) install $(INSTALL_ARGS)
	@touch $@

# ---------- 构建 ----------
.PHONY: build frontend server
build: server ## 完整构建(前端 + 后端), 产物在 dist/

frontend: $(FRONTEND_STAMP) ## 构建前端到 server/resources/app

$(FRONTEND_STAMP): $(FRONTEND_SOURCES) | $(NODE_MODULES)
	cd $(FRONTEND_DIR) && $(PKG_MANAGER) run build
	@test -f $@ || { echo "错误: 前端构建未生成 $@"; exit 1; }

server: $(FRONTEND_STAMP) ## 编译后端二进制(自动内嵌前端产物)
	@mkdir -p $(DIST)
	cd $(SERVER_DIR) && CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o ../$(DIST)/$(BIN) .
	@echo ">> $(DIST)/$(BIN)"

# ---------- 运行 ----------
.PHONY: run dev-web dev-frontend
run: build ## 构建并启动(桌面窗口; Linux 下为纯 Web 服务)
	./$(DIST)/$(BIN) $(ARGS)

dev-web: $(FRONTEND_STAMP) ## 以纯 Web 模式启动(端口 8787, 不弹窗)
	@mkdir -p $(DIST)
	cd $(SERVER_DIR) && CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -o ../$(DIST)/rdm-build .
	@echo ">> http://localhost:8787/"
	./$(DIST)/rdm-build $(ARGS)

dev-frontend: $(NODE_MODULES) ## 前端热更新开发服务器(端口 8899)
	cd $(FRONTEND_DIR) && $(PKG_MANAGER) run dev

# ---------- 检查 ----------
.PHONY: test vet fmt tidy
test: ## 运行后端测试
	cd $(SERVER_DIR) && CGO_ENABLED=$(CGO_ENABLED) $(GO) test ./...

vet: ## 运行 go vet
	cd $(SERVER_DIR) && CGO_ENABLED=$(CGO_ENABLED) $(GO) vet ./...

fmt: ## 格式化 Go 代码
	cd $(SERVER_DIR) && gofmt -w .

tidy: ## 整理 go.mod / go.sum
	cd $(SERVER_DIR) && $(GO) mod tidy

# ---------- 发布 ----------
.PHONY: build-linux build-windows release
build-linux: $(FRONTEND_STAMP) ## 交叉编译 Linux amd64
	@mkdir -p $(DIST)
	cd $(SERVER_DIR) && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o ../$(DIST)/rdm-linux-amd64 .

build-windows: $(FRONTEND_STAMP) ## 交叉编译 Windows amd64(固定 Go 1.24 工具链)
	@mkdir -p $(DIST)
	cd $(SERVER_DIR) && GOTOOLCHAIN=$(WIN_TOOLCHAIN) CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o ../$(DIST)/rdm-windows-amd64.exe .

release: build-linux build-windows ## 生成 Linux/Windows 发布产物(同 CI)
	@ls -lh $(DIST)

# ---------- 清理 ----------
.PHONY: clean distclean
clean: ## 删除构建产物(dist/ 与前端输出)
	rm -rf $(DIST) $(APP_DIR)

distclean: clean ## 连同 node_modules 一起清理
	rm -rf $(NODE_MODULES)

# ---------- 帮助 ----------
.PHONY: help
help:
	@echo "Web Redis Manager"
	@echo ""
	@echo "用法: make <target> [VAR=value]"
	@echo ""
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""
	@echo "变量: GO=$(GO)  PKG_MANAGER=$(PKG_MANAGER)  DIST=$(DIST)  BIN=$(BIN)  ARGS=\"...\""
