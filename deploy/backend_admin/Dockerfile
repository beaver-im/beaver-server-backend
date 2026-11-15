FROM golang:1.25 AS builder

WORKDIR /build
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -o backend_admin ./app/backend_admin

FROM alpine:latest

# 安装运行时依赖
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/backend_admin/backend_admin .

CMD ["./backend_admin", "-f", "/etc/backend.yaml"]
