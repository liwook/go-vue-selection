# syntax=docker/dockerfile:1.4
# 启用 BuildKit 1.4 前端解析器，支持 RUN --mount=type=cache 等语法（须放第一行）
# 构建上下文为 web/（docker-compose 中 context: ./web + dockerfile: Dockerfile）

# ---- 构建参数（构建时可在外部覆盖版本）----
# 版本对照：web/package.json 的 packageManager=pnpm@11.20.0、engines.node=^22.18.0 || ^24.11.0 || >=26.0.0
# node 用 24（LTS，满足要求）；nginx 用 1.30.4 稳定线
ARG NODE_VERSION=24.18.0
ARG NGINX_VERSION=1.30.4

# ---- 阶段 1：构建 ----
FROM node:${NODE_VERSION}-alpine AS builder
WORKDIR /build

# 启用并锁定 pnpm（与 web/package.json 的 packageManager 一致）
RUN corepack enable && corepack prepare pnpm@11.20.0 --activate

# 依赖下载走国内镜像（境内构建加速；境外机器可删此行）
RUN pnpm config set registry https://registry.npmmirror.com

# 依赖层：只拷依赖清单（变化极少，会被缓存）
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./

# 安装依赖（命中缓存则跳过，避免每次改源码都重装）
# 不能加 --ignore-scripts：依赖的 postinstall 负责放置平台二进制。
# prepare 的 lefthook install 已容错(|| true)，容器内无 .git 也不致命。
RUN --mount=type=cache,id=vue_admin_pnpm-store,target=/root/.pnpm-store \
    --mount=type=cache,id=vue_admin_pnpm-build,target=/root/.cache/pnpm \
    pnpm install --frozen-lockfile

# 源码层：经常变化，但不影响上面的依赖缓存
COPY . .

# 构建（生产模式）：产物输出到 dist
RUN pnpm build:prod

# ---- 阶段 2：运行 ----
FROM nginx:${NGINX_VERSION}-alpine

# 复制构建产物
COPY --from=builder /build/dist /usr/share/nginx/html

# 复制 Nginx 配置（含 /api 反代到 server:9000，server 为 compose service 名非容器名）
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
