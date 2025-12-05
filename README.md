# UE Digital Twin 后端框架

企业级、高并发的 Gin 后端脚手架，集成 Postgres、Redis、JWT 鉴权、Casbin RBAC+ABAC 权限控制、Prometheus 指标、pprof 诊断、结构化日志与优雅停机。

## 快速启动
- 启动依赖服务（Postgres + Redis）：
  - `docker compose up -d`
- 启动后端（默认配置）：
  - `go run ./cmd/server`
- 指定配置文件启动（TOML）：
  - `go run ./cmd/server -config configs/config.toml`
- 构建二进制：
  - `go build -o bin/server ./cmd/server`
  - 指定配置运行：`./bin/server -config b:/path/to/config.toml`

## 依赖服务
- Postgres（开发）
  - 镜像：`postgres:16-alpine`
  - 端口：`5432`
  - 默认库：`uedt`，用户：`postgres`，密码：`postgres`
  - Compose 路径：`docker-compose.yml`
- Redis（开发）
  - 镜像：`redis:7-alpine`
  - 端口：`6379`
  - AOF 持久化，健康检查已启用

## 配置文件（TOML）
- 位置：`configs/config.toml`
- 可通过参数 `-config` 或环境变量 `CONFIG_PATH` 指定自定义路径
- 关键段落：
  - `[app]`：应用名、环境
  - `[server]`：监听地址、读写超时、请求头限制
  - `[server.tls]`：HTTPS 开关与证书路径（PEM）
  - `[rateLimit]`：按 IP 令牌桶限流 `rps/burst`
  - `[log]`：Zap 日志级别、编码、文件滚动策略
  - `[cors]`：跨域来源、方法、头
  - `[timeout]`：请求超时中间件开关与时长
  - `[metrics]`：Prometheus 指标开关
  - `[pprof]`：pprof 开关
  - `[database]`：Postgres DSN 与连接池参数
  - `[redis]`：地址、密码、DB、连接池参数
  - `[auth]`：JWT 密钥、签发者与过期时间

## 服务接口
- 健康检查：`GET /healthz`
- 指标暴露：`GET /metrics`
- 诊断：`/debug/pprof`
- 版本接口：
  - `GET /api/v1/ping` → 返回 `{"message":"pong"}`
- 令牌签发：
  - `POST /api/v1/token`
  - 请求体示例：`{"name":"alice","user_id":"u1","dept":"finance","roles":["role_admin"]}`
  - 响应：`{"token":"<jwt>"}`
- 受保护接口（需要 `Authorization: Bearer <jwt>`）：
  - `GET /api/v1/secure/profile`
  - `GET /api/v1/secure/report`
  - `PUT /api/v1/secure/items/:id`
- WebSocket：
  - 握手端点：`GET /api/v1/ws`（升级为 WebSocket 长连接）
  - 支持广播与心跳（服务端 `ping`，客户端 `pong`）

## 权限模型
- 框架：Casbin（GORM Adapter）
- 模型文件：`configs/casbin_model.conf`
- RBAC + ABAC 组合：
  - 角色继承：`g(sub, role)`
  - ABAC 属性：主体的 `Dept/IsAdmin` 与资源、动作匹配
  - 路径匹配：`keyMatch2`，动作匹配：`regexMatch`
- 策略种子：应用启动时加载（示例）：
  - `role_admin`：允许访问 `/api/v1/secure/*` 的 `GET|POST|PUT|DELETE`
  - `role_user`：允许 `GET /api/v1/secure/profile`
  - `finance` 部门允许 `GET /api/v1/secure/report`

## 目录结构
- `cmd/server`：启动入口与参数解析（支持 `-config`）
- `internal/app`：Fx 依赖注入与生命周期管理
- `internal/config`：Viper 配置加载（支持 TOML 与默认值）
- `internal/log`：Zap 结构化日志 + Lumberjack 滚动切割
- `internal/router`：Gin 路由装配与中间件
- `internal/handler`：处理函数（公共与受保护）
- `internal/middleware`：认证、授权、限流、超时、CORS、访问日志、恢复
- `internal/server`：HTTP 服务器参数
- `internal/db`：Postgres（GORM）连接与池化
- `internal/cache`：Redis 客户端
- `internal/security`：Casbin Enforcer 与策略种子
- `configs/`：TOML 配置与权限模型
- `internal/ws`：WebSocket Hub 与客户端管理

## 日志与可观测性
- 日志：`logs/app.log`（默认开启滚动、压缩）
- 指标：Prometheus 格式 `/metrics`
- 诊断：`/debug/pprof`

## 常用命令
- 启动依赖：`docker compose up -d`
- 停止依赖：`docker compose down`
- 本地启动（默认配置）：`go run ./cmd/server`
- 本地启动（指定配置）：`go run ./cmd/server -config configs/config.toml`
- 启用 HTTPS（示例）：
  - 在 `configs/config.toml` 中设置：
    - `[server.tls]`
    - `enabled = true`
    - `certFile = "configs/server.crt"`
    - `keyFile = "configs/server.key"`
  - 启动：`go run ./cmd/server -config configs/config.toml`
  - 建议将 `server.addr` 设置为 `:8443` 或 `:443`
- 构建二进制：`go build -o bin/server ./cmd/server`
- 访问健康：`curl http://localhost:8080/healthz`
- 申请令牌：`curl -X POST http://localhost:8080/api/v1/token -H "Content-Type: application/json" -d '{"name":"alice","user_id":"u1"}'`
- 访问受保护接口：`curl -H "Authorization: Bearer <jwt>" http://localhost:8080/api/v1/secure/profile`
- WebSocket 测试：
  - 使用 `wscat`（需安装：`npm i -g wscat`）：
    - 连接：`wscat -c ws://localhost:8080/api/v1/ws`
    - 发送：在客户端输入任意文本，所有连接将收到广播
    - 携带令牌（可选）：`wscat --header 'Authorization: Bearer <jwt>' -c ws://localhost:8080/api/v1/ws`
  - 浏览器：`new WebSocket('ws://localhost:8080/api/v1/ws')`

## 生产建议
- 修改 `auth.jwtSecret` 为强随机密钥
- CORS 配置为明确来源而非 `*`
- 根据负载调整连接池与限流参数
- 接入 OpenTelemetry 与集中式日志/指标系统
- 将策略与分组改为数据库管理并提供后台接口
 - WebSocket 建议：
   - 将端点移至需要认证的分组或在握手处强制校验 `Authorization`
   - 为广播添加房间/主题以减少无关推送
   - 调整心跳与读写缓冲以适配高并发场景（默认 `ping` 30s）
