.PHONY: build-frontend build-backend build run clean

# 构建前端并输出到 backend/internal/web/dist
build-frontend:
	cd frontend && npm run build

# 构建单一二进制（含内嵌前端）
build-backend: build-frontend
	cd backend && go build -o bin/server ./cmd/server

build: build-backend

# 本地运行（API + 前端页面，端口见 backend/config.yaml）
run: build
	cd backend && ./bin/server

clean:
	rm -rf backend/bin frontend/dist
