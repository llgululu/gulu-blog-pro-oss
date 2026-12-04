.PHONY: dev dev-frontend dev-server run build \
       build-frontend build-server build-linux \
       install-air tidy tidy-frontend clean clean-frontend \
       seed docker-up docker-down docker-build \
       help

# ─────────────────────────── 帮助 ───────────────────────────
help: ## 显示此帮助信息
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ─────────────────────────── 开发 ───────────────────────────
dev: ## 同时启动前端和后端（后端热加载）
	@echo "==> 启动后端 (air 热加载)..."
	@cd server && air & \
	echo "==> 启动前端 (vite)..."
	@cd web && npm run dev

dev-frontend: ## 仅启动前端开发服务器
	cd web && npm run dev

dev-server: ## 仅启动后端热加载（需先 install-air）
	cd server && air

# ─────────────────────────── 运行 / 构建 ───────────────────────────
run: ## 普通运行后端（不热加载）
	cd server && go run ./cmd/server

build: build-frontend build-server ## 构建前后端

build-frontend: ## 构建前端到 web/dist
	cd web && npm run build

build-server: ## 编译后端到 server/tmp/server
	cd server && go build -o ./tmp/server ./cmd/server

# 环境变量通过 make 的 target 级 export 注入，兼容 Windows（cmd）与 Linux/macOS
build-linux: export CGO_ENABLED=0
build-linux: export GOOS=linux
build-linux: export GOARCH=amd64
build-linux: ## 交叉编译 Linux amd64 后端（部署用，输出 server/bin/server-linux-amd64）
	cd server && go build -ldflags="-s -w" -o ./bin/server-linux-amd64 ./cmd/server

# ─────────────────────────── 工具链 ───────────────────────────
install-air: ## 安装 air 后端热加载工具
	go install github.com/air-verse/air@latest

tidy: tidy-server ## 整理所有依赖
tidy-server:
	cd server && go mod tidy
tidy-frontend: ## 整理前端依赖
	cd web && npm install

# ─────────────────────────── 数据 ───────────────────────────
seed: ## 运行种子数据脚本（创建初始管理员等，需在 server/ 下有 .env）
	cd server && go run ./cmd/seed

# ─────────────────────────── Docker ───────────────────────────
docker-up: ## 启动后端 Docker 服务（app, mongo, redis）
	docker compose up -d

docker-down: ## 停止所有 Docker 服务
	docker compose down

docker-build: ## 构建所有 Docker 镜像
	docker compose build

# ─────────────────────────── 清理 ───────────────────────────
clean: clean-server ## 清理所有构建产物
clean-server:
	cd server && rm -rf ./tmp ./build-errors.log
clean-frontend: ## 清理前端构建产物
	cd web && rm -rf ./dist
