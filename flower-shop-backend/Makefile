.PHONY: build run test clean docker-up docker-down

# 变量
BINARY_NAME=flower-shop-backend
BUILD_DIR=build

# 构建
build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/main.go

# 运行
run:
	go run ./cmd/main.go

# 测试
test:
	go test -v ./...

# 清理
clean:
	rm -rf $(BUILD_DIR)
	go clean

# 安装依赖
deps:
	go mod download

# Docker 构建
docker-build:
	docker build -f docker/Dockerfile -t $(BINARY_NAME):latest .

# Docker 启动所有服务
docker-up:
	cd docker && docker-compose up -d

# Docker 停止所有服务
docker-down:
	cd docker && docker-compose down

# Docker 查看日志
docker-logs:
	cd docker && docker-compose logs -f app

# 格式化代码
fmt:
	go fmt ./...

# 生成文档
docs:
	go run cmd/main.go

# 帮助
help:
	@echo "Available targets:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  deps        - Install dependencies"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-up   - Start all Docker services"
	@echo "  docker-down - Stop all Docker services"
	@echo "  docker-logs - View Docker logs"
	@echo "  fmt         - Format code"
	@echo "  help        - Show this help"
