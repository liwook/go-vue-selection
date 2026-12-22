# go-vue-selection

前后端同仓的**中后台脚手架**，内置 Vue3 管理后台与数据大屏（`/screen`）。前端和后端平级，仓库根不承载任何 JS 工程配置。

- 前端：`web/`（Vue3 + Vite + TypeScript，工程名 `vue_admin`）
- 后端：`server/`（Go + Gin），数据库：PostgreSQL

## 仓库布局

```text
go-vue-selection/
├── README.md                 # 项目说明
├── .gitattributes            # 统一换行符为 LF
├── .gitignore
├── .markdownlint-cli2.jsonc  # Markdown 检查配置
├── lefthook.yml              # 统一 Git 钩子（pre-commit / commit-msg）
├── docker-compose.yaml       # 全栈一键启动
├── web/                      # 唯一 JS 包
│   ├── package.json          # 前端 + 工程工具依赖
│   ├── pnpm-lock.yaml        # 唯一前端锁文件
│   ├── pnpm-workspace.yaml   # pnpm 11 项目级设置，不是多包 workspace
│   ├── .npmrc
│   ├── vite.config.ts        # Vite + Vite+ 配置
│   ├── Dockerfile
│   ├── nginx.conf
│   └── src/ ...
└── server/                   # Go + Gin（handler / service / repository 分层）
    ├── go.mod  main.go
    ├── etc/config.toml.example
    └── docker-compose.yaml   # 仅后端 + PG
```

## 技术栈

- 前端：Vue3 + Vite + TypeScript，UI 用 Element Plus，请求封装用 `openapi-fetch`（类型来自 Swagger 生成的 `src/api/schema.d.ts`，clone 即跑）
- 后端：Go + Gin，接口经 Swagger 生成 OpenAPI schema，配置走 `server/etc/config.toml`（TOML 格式，由 koanf 解析，可用 `VUE_ADMIN_*` 环境变量覆盖）
- 数据：PostgreSQL（容器化自带 18.7），前端构建为纯静态产物，由 Nginx / Docker 托管
- 工程化：Vite+ 统一 Oxlint / Oxfmt / 类型检查 / 构建；lefthook 统一 Git 钩子

## 环境要求

- Node.js `^22.18.0 || ^24.11.0 || >=26.0.0`（Vite+ 1.x 与 pnpm 11 的要求，建议 24.x LTS）
- [pnpm](https://pnpm.io/)（`corepack enable` 或 `npm i -g pnpm`；仓库锁定 `pnpm@11.20.0`）
- Go 1.26+
- Docker + Docker Compose（仅容器化启动时需要）
- PostgreSQL：容器化方式由 docker-compose 中的 pg 服务（postgres:18.7）提供

## 快速开始

默认账号（首次启动且数据库 `users` 表为空时，seed 会自动写入，密码均为 `111111`）：

- 管理员：`admin / 111111`
- 普通用户：`user / 111111`

### 方式一：容器化一键全栈（推荐，一条命令同时启动前端 + 后端 + 数据库）

在**仓库根目录**执行：

```bash
# 无需 .env：pg 密码与 jwt_secret 均已在 compose / config.toml.example 内置默认值
docker compose up -d --build
```

- 访问站点：<http://localhost>
- 对外仅暴露 80（前端 Nginx），`/api` 由 Nginx 反代到后端 `server:9000`，数据库端口不对外暴露
- 容器内使用 `etc/config.toml.example` 作默认配置，postgres 密码与 jwt_secret 均内置默认（`postgres` / 演示密钥），**无需 `.env`、无需本地私有 `config.toml`**；如需自定义，可用 `VUE_ADMIN_*` 环境变量覆盖

### 方式二：本地开发（前后端分离，热更新）

```bash
# 1. 安装前端依赖（web 是唯一 JS 包）
cd web
pnpm install
cp .env.example .env.development
#   然后将 .env.development 中的 API_PROXY_TARGET 改成你本地/可达的后端地址（默认 http://localhost:9000）
cd ..

# 2. 准备后端本地配置
cp server/etc/config.toml.example server/etc/config.toml
#   若 PG 是远程的，请把 config.toml 的 postgres.host 改成对应地址

# 3. 启动 PostgreSQL 容器（后端依赖 PG）
cd server
docker compose up -d pg

# 4. 后端本地运行（沿用上一步的 server 目录）
swag init -g main.go -o api --parseInternal
go run .

# 5. 另开终端启动前端开发服务器（5173）
cd web
pnpm dev
#   访问 http://localhost:5173，默认账号见开头
```

- 前端开发服务器：<http://localhost:5173>
- 后端健康检查：<http://localhost:9000/health>
- 后端 Swagger：执行 `cd server && make swagger`，访问 <http://localhost:9000/swagger/index.html>

> 本地开发没有根目录 `pnpm dev`；前端命令统一在 `web/` 内执行。

## 生产部署

前端构建为纯静态产物，打包与 Nginx / Docker 部署见 [`web/docs/13.阶段16·打包与上线部署.md`](./web/docs/13.阶段16·打包与上线部署.md)。

## 文档索引

分阶段的实现指南、后端分层规范等详细文档见仓库 [`web/docs/`](./web/docs/) 与 [`server/docs/`](./server/docs/) 目录；工程化配置见 [`工程化配置指南.md`](./工程化配置指南.md)。
