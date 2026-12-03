# 构建流程指南

本文档描述 chain 项目从源码到可运行产物的完整构建流程。

## 一、环境要求

| 工具 | 版本要求 | 用途 |
|------|----------|------|
| Go | >= 1.26 | 后端编译 |
| Node.js | >= 26（npm 11+） | 前端构建 |
| MySQL | >= 5.7 | 业务数据库 |
| Docker | 近期稳定版（可选） | 容器化部署 |

> 国内网络建议：Go 设置 `GOPROXY=https://goproxy.cn,direct`，npm 可按需配置 registry 镜像。

## 二、三种运行形态

| 形态 | 产物 | 适用场景 |
|------|------|----------|
| 开发模式 | 前端 Vite 热更新 + 后端 `go run` | 改代码调试，`/api` 由 Vite 代理到 :8080 |
| 单一二进制 | `backend/bin/server`（约 33MB，内嵌前端） | 部署，仅需一个文件 + 配置文件 |
| Docker 镜像 | `chain-admin`（约 49MB） | 容器化部署 |

## 三、数据库初始化（首次）

```bash
mysql -u root -p -e "CREATE DATABASE chain DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
```

后端首次启动时自动完成：

1. XORM `Sync2` 建表/补列（user、wallet、node、transfer、receiver）
2. 写入种子数据：
   - 管理员账号 `admin / admin123`（密码 bcrypt 加密）
   - 演示链节点、钱包、转账与接收记录

## 四、配置文件

后端读取 YAML 配置，默认路径 `backend/config.yaml`（已 gitignore，**含真实密码，不入库不入镜像**）：

```bash
cp backend/config.yaml.example backend/config.yaml   # 首次使用，按环境修改
```

```yaml
server:
  addr: ":8080"          # HTTP 监听地址
database:
  host: "127.0.0.1"
  port: "3306"
  user: "root"
  password: "..."
  name: "chain"
auth:
  secret: "生产环境请改为随机长字符串"   # 登录令牌签名密钥
```

启动参数 `-config` 可指定其他路径：`./server -config /etc/chain/config.yaml`。

## 五、本地开发构建流程

```bash
# 终端 1：后端
cd backend
go mod download
go run ./cmd/server          # 监听 :8080

# 终端 2：前端（热更新）
cd frontend
npm install
npm run dev                  # 监听 :5173，/api 代理到 :8080
```

浏览器打开 http://localhost:5173 ，使用 `admin / admin123` 登录。

## 六、生产构建流程（单一二进制）

构建分两步，**顺序固定**（后端编译时用 `go:embed` 打包前端产物）：

```
npm run build ──► backend/internal/web/dist ──► go:embed ──► bin/server
```

```bash
# 步骤 1：构建前端（Vite 输出直接写到后端 embed 目录）
cd frontend && npm run build

# 步骤 2：编译后端（前端产物嵌入二进制）
cd backend && go build -o bin/server ./cmd/server
```

或使用根目录 Makefile 一步到位：

| 命令 | 作用 |
|------|------|
| `make build-frontend` | 仅构建前端 |
| `make build-backend` | 构建前端 + 编译后端二进制 |
| `make build` | 同 build-backend |
| `make run` | 构建并启动（:8080，页面 + API 同端口） |

部署只需拷贝两个文件：`backend/bin/server` + `backend/config.yaml`。

> 注意：`backend/internal/web/dist` 不入库（gitignore，保留 `.gitkeep` 占位）。
> 拉取源码后必须先执行 `make build-frontend`，否则 `go build` 因 embed 目录为空而失败。

## 七、Docker 构建流程

三阶段构建（见根目录 `Dockerfile`）：

```
阶段 1  node:26-alpine      npm ci + vite build（产物写入 /app/backend/internal/web/dist）
阶段 2  golang:1.26-alpine  go mod download（GOPROXY 国内代理）+ go build（embed 前端）
阶段 3  alpine:3.20         仅拷贝二进制 + 配置模板 + tzdata
```

```bash
# 构建镜像
docker build -t chain-admin .

# 运行（配置挂载 + 宿主机网络访问）
docker run -d -p 8080:8080 \
  --add-host host.docker.internal:host-gateway \
  -v $(pwd)/deploy/config.docker.yaml:/app/config.yaml:ro \
  chain-admin
```

或使用 docker-compose（推荐）：

```bash
cp deploy/config.docker.yaml.tmpl deploy/config.docker.yaml   # 填入数据库密码
docker compose up -d
```

要点：

- 镜像内**不含真实配置**（`.dockerignore` 排除 `backend/config.yaml`），运行时挂载 `/app/config.yaml`
- `deploy/config.docker.yaml`（含密码）同样 gitignore；数据库 host 填 `host.docker.internal`
- `--add-host host.docker.internal:host-gateway` 用于容器解析宿主机地址（compose 已内置）

## 八、常见问题（FAQ）

| 现象 | 原因与解决 |
|------|------------|
| `go mod download` TLS 超时 | 容器/国内网络访问 proxy.golang.org 不稳定，Dockerfile 已内置 `GOPROXY=https://goproxy.cn,direct`；本机可 `go env -w GOPROXY=https://goproxy.cn,direct` |
| `config file not found: config.yaml` | 未创建配置文件，按第四节复制 example 并填写 |
| `go build` 报 embed 目录不存在/为空 | 先执行 `make build-frontend` |
| 容器报 `lookup host.docker.internal: no such host` | `docker run` 缺少 `--add-host host.docker.internal:host-gateway` |
| 容器连不上 MySQL | 数据库 host 应为 `host.docker.internal`（宿主机 MySQL）；MySQL 未监听外网时需检查 bind-address |
| npm 安装 esbuild 报 `spawn sh ENOENT` | 多为上一次安装被中断留下的脏状态：`rm -rf frontend/node_modules frontend/package-lock.json` 后重装 |
| 前端页面白屏/仍是旧版 | 二进制内嵌的是编译时的前端产物，重新 `make build-backend` 并重启 |

## 九、验证构建结果

```bash
# 后端健康检查
curl http://localhost:8080/api/health

# 登录获取令牌
curl -s -X POST http://localhost:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}'

# 带令牌访问业务接口
curl -s -H "Authorization: Bearer <token>" http://localhost:8080/api/stats
```

浏览器打开 `http://localhost:8080` 应显示管理后台登录页。
