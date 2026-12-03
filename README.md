# chain

前后端分离的链上管理后台。

> 完整构建流程见 [BUILD.md](BUILD.md)。

- `backend/` — Golang (Gin + XORM + MySQL) 后端
- `frontend/` — Vue 3 (Vite + Vue Router + Pinia + Element Plus) 管理后台

## 功能

- 登录认证（HMAC 令牌，24 小时有效）
- 仪表盘统计（用户 / 钱包 / 节点 / 转账 / 接收记录数量）
- 用户管理：用户名、密码（bcrypt 加密）、最近一次登录时间
- 钱包管理：钱包名称、钱包地址、keystore 内容
- 节点管理：链的标志、链的名称、endpoint
- **发起转账（真实上链）**：选择节点 + 发送者钱包 + 接收地址（选钱包或手动输入）+ 数量，输入钱包 keystore 密码解锁后签名广播；成功后写入转账记录（含交易哈希），接收地址自动记入接收者记录。EVM 兼容链（keystore 为 Web3 标准格式）
- 转账记录 / 接收者记录：只读列表 + 搜索分页

## 数据库

首次启动时自动建表（XORM Sync2），并写入种子数据：

- 管理员账号：`admin` / `admin123`
- 示例链节点、钱包、转账与接收记录

## 运行

前后端已集成：前端构建产物通过 `go:embed` 打进后端二进制，**一个进程、一个端口**（默认 :8080）同时提供页面和 API。

### 一键构建 + 运行

```bash
make run          # 构建前端 -> 编译单一二进制 -> 启动
```

浏览器打开 http://localhost:8080 ，用 `admin / admin123` 登录。

### 后端单独运行

```bash
cd backend
cp config.yaml.example config.yaml   # 首次使用时复制并修改数据库连接
go run ./cmd/server                  # 或 make build-backend 后运行 bin/server
```

配置文件为 `backend/config.yaml`（支持 `-config` 参数指定路径）：

```yaml
server:
  addr: ":8080"
database:
  host: "127.0.0.1"
  port: "3306"
  user: "root"
  password: "..."
  name: "chain"
auth:
  secret: "生产环境请改为随机长字符串"
```

### Docker 部署

多阶段构建（Node 构建前端 → Go 编译 → Alpine 运行），产物为单一镜像：

```bash
docker build -t chain-admin .
# 运行（配置文件挂载；--add-host 让容器访问宿主机 MySQL）
docker run -d -p 8080:8080 \
  --add-host host.docker.internal:host-gateway \
  -v $(pwd)/deploy/config.docker.yaml:/app/config.yaml:ro \
  chain-admin
```

或使用 compose（`deploy/config.docker.yaml` 含密码不入库，首次从模板复制）：

```bash
cp deploy/config.docker.yaml.tmpl deploy/config.docker.yaml   # 填入数据库密码
docker compose up -d
```

### 前端单独开发（热更新）

修改前端代码时无需重编后端，走 Vite 开发服务器 + 代理：

```bash
cd frontend
npm run dev     # http://localhost:5173，/api 代理到 :8080
```

改动完成后 `make build` 重新打进二进制即可。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/health` | 健康检查（公开） |
| POST | `/api/auth/login` | 登录（公开） |
| GET | `/api/stats` | 仪表盘统计 |
| GET/POST | `/api/users` | 用户列表 / 新建 |
| PUT/DELETE | `/api/users/:id` | 修改 / 删除用户 |
| GET/POST | `/api/wallets` | 钱包列表 / 新建 |
| PUT/DELETE | `/api/wallets/:id` | 修改 / 删除钱包 |
| GET/POST | `/api/nodes` | 节点列表 / 新建 |
| PUT/DELETE | `/api/nodes/:id` | 修改 / 删除节点 |
| GET | `/api/transfers` | 转账记录列表 |
| POST | `/api/transfers/send` | 真实上链转账（keystore 解密签名广播） |
| GET | `/api/wallets/:id/balance` | 钱包链上余额（?nodeId= 指定节点） |
| GET | `/api/receivers` | 接收者记录列表 |

除 health/login 外均需 `Authorization: Bearer <token>`。

## 目录结构

```
backend/
├── cmd/server/        # 程序入口
├── config.yaml.example
├── internal/
│   ├── auth/          # 令牌签发与校验
│   ├── config/        # YAML 配置加载
│   ├── database/      # XORM 引擎、建表、种子数据
│   ├── handler/       # HTTP 处理器
│   ├── middleware/    # CORS、登录认证
│   ├── model/         # 数据模型（XORM 标签）
│   ├── repository/    # 数据访问层
│   ├── router/        # 路由注册
│   ├── service/       # 业务逻辑
│   └── web/           # go:embed 内嵌前端构建产物（dist）+ SPA 托管
└── pkg/               # 可复用工具（response 等）

frontend/              # Vue3 源码，构建产物输出到 backend/internal/web/dist
├── src/
│   ├── api/           # 请求封装与各资源 API
│   ├── components/    # 后台整体布局
│   ├── router/        # 路由与登录守卫
│   ├── stores/        # Pinia（登录状态）
│   ├── utils/         # 时间格式化等工具
│   └── views/         # 登录、仪表盘、5 个管理页
└── vite.config.js     # 构建输出目录 + 开发代理
```
