FROM golang:1.25 AS builder

WORKDIR /build
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -o admin_api ./app/admin/admin_api

FROM alpine:latest

# 安装运行时依赖
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/admin_api/admin_api .

CMD ["./admin_api", "-f", "/etc/admin.yaml"]
