.PHONY: help build run clean test docker-up docker-down docker-logs migrate

# 默认目标
help:
	@echo "可用命令："
	@echo "  make build        - 构建应用"
	@echo "  make run          - 运行应用"
	@echo "  make clean        - 清理构建文件"
	@echo "  make test         - 运行测试"
	@echo "  make docker-up    - 启动所有 Docker 服务"
	@echo "  make docker-down  - 停止所有 Docker 服务"
	@echo "  make docker-logs  - 查看 Docker 日志"
	@echo "  make deps         - 下载依赖"
	@echo "  make tidy         - 整理依赖"

# 构建应用
build:
	@echo "正在构建应用..."
	@go build -o bin/api cmd/api/main.go
	@echo "构建完成: bin/api"

# 运行应用
run:
	@echo "正在启动应用..."
	@go run cmd/api/main.go

# 清理构建文件
clean:
	@echo "正在清理构建文件..."
	@rm -rf bin/
	@go clean
	@echo "清理完成"

# 运行测试
test:
	@echo "正在运行测试..."
	@go test -v -cover ./...

# 运行测试并生成覆盖率报告
test-coverage:
	@echo "正在生成测试覆盖率报告..."
	@go test -coverprofile=coverage.txt ./...
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 启动 Docker 服务
docker-up:
	@echo "正在启动 Docker 服务..."
	@docker-compose up -d
	@echo "Docker 服务已启动"

# 停止 Docker 服务
docker-down:
	@echo "正在停止 Docker 服务..."
	@docker-compose down
	@echo "Docker 服务已停止"

# 查看 Docker 日志
docker-logs:
	@docker-compose logs -f

# 仅启动数据库服务
docker-db:
	@echo "正在启动数据库服务..."
	@docker-compose up -d postgres redis
	@echo "数据库服务已启动"

# 下载依赖
deps:
	@echo "正在下载依赖..."
	@go mod download
	@echo "依赖下载完成"

# 整理依赖
tidy:
	@echo "正在整理依赖..."
	@go mod tidy
	@echo "依赖整理完成"

# 格式化代码
fmt:
	@echo "正在格式化代码..."
	@go fmt ./...
	@echo "代码格式化完成"

# 检查代码
lint:
	@echo "正在检查代码..."
	@golangci-lint run ./...
	@echo "代码检查完成"

# 构建 Docker 镜像
docker-build:
	@echo "正在构建 Docker 镜像..."
	@docker build -t archi-gen-domain:latest .
	@echo "Docker 镜像构建完成"

# 开发模式（启动数据库并运行应用）
dev: docker-db
	@sleep 3
	@echo "正在启动应用..."
	@go run cmd/api/main.go
