# syntax=docker/dockerfile:1

# ---------- 阶段 1：构建前端 ----------
FROM node:26-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
# 产物输出到 /app/backend/internal/web/dist（见 vite.config.js 的 outDir）
RUN npm run build

# ---------- 阶段 2：编译后端（含内嵌前端） ----------
FROM golang:1.26-alpine AS backend-builder
# 国内网络下 proxy.golang.org 不稳定，使用国内 Go 模块代理
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /app/backend
# 先复制 go.mod/go.sum 利用层缓存下载依赖
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# 放入前端构建产物供 go:embed 打包
COPY --from=frontend-builder /app/backend/internal/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---------- 阶段 3：运行 ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /out/server ./server
# 仅内置配置模板；真实 config.yaml（含密码）请在运行时挂载
COPY backend/config.yaml.example ./config.yaml.example
EXPOSE 8080
ENTRYPOINT ["./server"]
CMD ["-config", "/app/config.yaml"]
