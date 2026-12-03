# chain

前后端分离的链上管理后台。

- `backend/` — Golang (Gin + XORM + MySQL) 后端
- `frontend/` — Vue 3 (Vite + Vue Router + Pinia + Element Plus) 管理后台

## 功能

- 登录认证（HMAC 令牌，24 小时有效）
- 仪表盘统计（用户 / 钱包 / 节点 / 转账 / 接收记录数量）
- 用户管理：用户名、密码（bcrypt 加密）、最近一次登录时间
- 钱包管理：钱包名称、钱包地址、keystore 内容
- 节点管理：链的标志、链的名称、endpoint
- 转账记录 / 接收者记录：只读列表 + 搜索分页

## 数据库

首次启动时自动建表（XORM Sync2），并写入种子数据：

- 管理员账号：`admin` / `admin123`
- 示例链节点、钱包、转账与接收记录

## 运行

### 后端（默认监听 :8080）

```bash
# 1. 准备配置（已含真实密码的 config.yaml 不会被提交）
cd backend
cp config.yaml.example config.yaml   # 按实际环境修改数据库连接

# 2. 创建数据库（如尚未创建）
mysql -u root -p -e "CREATE DATABASE chain DEFAULT CHARACTER SET utf8mb4"

# 3. 启动
go run ./cmd/server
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

### 前端（默认监听 :5173）

```bash
cd frontend
npm install
npm run dev
```

开发模式下 Vite 把 `/api` 代理到 `http://localhost:8080`。浏览器打开 http://localhost:5173 ，用 `admin / admin123` 登录。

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
│   └── service/       # 业务逻辑
└── pkg/               # 可复用工具（response 等）

frontend/
├── src/
│   ├── api/           # 请求封装与各资源 API
│   ├── components/    # 后台整体布局
│   ├── router/        # 路由与登录守卫
│   ├── stores/        # Pinia（登录状态）
│   ├── utils/         # 时间格式化等工具
│   └── views/         # 登录、仪表盘、5 个管理页
└── vite.config.js     # /api 代理到后端
```
