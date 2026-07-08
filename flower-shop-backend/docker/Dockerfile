# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 设置 Go 代理
ENV GOPROXY=https://goproxy.cn,direct
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN go build -o main ./cmd/main.go

# 运行阶段
FROM alpine:latest

WORKDIR /app

# 安装 CA 证书
RUN apk --no-cache add ca-certificates

# 复制构建产物
COPY --from=builder /app/main .
COPY --from=builder /app/configs/config.yaml ./configs/

# 暴露端口
EXPOSE 8080

# 启动应用
CMD ["./main"]
