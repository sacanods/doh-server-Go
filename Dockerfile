# 多阶段构建 Dockerfile，用于 Google Cloud Run 和其他容器平台

# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 复制 go mod 文件
COPY go.mod ./

# 复制源代码
COPY main.go ./

# 构建二进制文件
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o doh-server .

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=builder /app/doh-server .

# 暴露端口 8080（Cloud Run 默认端口） 
EXPOSE 8080

# 设置默认环境变量
ENV PORT=8080 \
    CACHE_TTL=600 \
    BATCH_SIZE=3 \
    TIMEOUT=4

# 运行服务
CMD ["./doh-server"]
