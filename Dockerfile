# 构建阶段：只负责把二进制编出来，镜像 tag 为 beaver_server_backend
# 运行镜像见 deploy/Dockerfile（FROM beaver_server_backend，按 BIN 取单个二进制）
FROM golang:alpine AS builder
LABEL stage=gobuilder

ENV CGO_ENABLED=0
ENV GOPROXY=https://goproxy.cn,direct

RUN apk add --no-cache tzdata

WORKDIR /build

COPY go.mod .
COPY go.sum .

COPY . .
RUN go mod tidy

# ==================== BACKEND 相关服务 ====================
# backend_admin（后台管理服务，40000）
RUN go build -ldflags="-s -w" -o backend_admin/backend_admin app/backend_admin/backend.go
