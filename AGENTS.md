# AGENTS.md

## 技术栈
- Go 1.27、Fiber v3、logrus、`joho/godotenv`、PostgreSQL、GORM + `gorm.io/gen`、`imroc/req/v3`。
- 仓库没有 README、CI、linter；测试目前为空，提交前至少跑 `go build ./... && go vet ./... && go test ./...`。

## 常用命令
- 本地运行：`make run`（会以 `DB_HOST=127.0.0.1` 覆盖 `.env`；`.env` 里的 `postgres` 是给 compose 用的）。
- 构建：`make build`（产物 `bin/oyasumi`）。
- 生成 GORM 代码：`make gen`，需连接真实 PostgreSQL；输出 `internal/repository/query`、`internal/repository/model`，不要手改生成物。
- 测试：`make test`（即 `go test ./...`）。
- 容器：`make up` / `make down`；app 暴露 18848，容器内 `HTTP_ADDR=:18848`。

## 启动与配置
- `bootstrap.Build` 启动时连接并 ping PostgreSQL，不可达直接退出。`DB_HOST`、`DB_USER`、`DB_NAME` 必填，配置校验在 `internal/config/config.go`。
- `.env` 由 `godotenv.Load()` 加载，不覆盖已存在的进程环境变量；Makefile 靠这一点覆盖 `DB_HOST`。
- `docker-compose.yml` 用显式 `${VAR:-default}` 环境变量，不使用 `env_file`。
- `deploy/postgres/init.sql` 只在数据卷为空时执行；改 SQL 需重建数据卷（`docker compose down -v`）或手动执行。
- 高德 Key 写在 `internal/httpclient/client.go` 的 `amapKey` 常量中，不走环境变量/配置。

## 架构与约定
- 入口 `cmd/server/main.go` → `internal/bootstrap.Build`（`deps.go` 手动装配）→ `App.Run`。
- `App.Run` 会把所有 controller 注册到全局 `/api` 分组；controller 的 `Register` 内使用相对路径（health 为 `/ping`，nominatim 为 `/nominatim`）。新增 controller 实现 `Register(r fiber.Router)` 并在 `bootstrap.Build` 注册。
- 分层：`controller` → `service` → `repository`（接口）→ 生成的 `query`/`model`。repository 查询通过 `.WithContext(ctx)` 传上下文。
- controller 负责参数解析/校验、HTTP 状态码和响应格式；service 只返回模型和标准 `error`（`errors.New`/`fmt.Errorf`），不要定义 HTTP 状态码或自定义 error 类型；正常“无结果”返回 `(nil, nil)`。
- 同包模型放 `xxx_model.go`（下划线，不用 `.model.go`）。
- 普通接口统一走 `internal/pkg/response`（`{st,msg,data}`，成功 `st=0`），handler 返回 `internal/pkg/errs` 的 `*errs.Error`，由 Fiber error handler 转换；不要手写临时错误 JSON。
- HTTP 客户端统一放 `internal/httpclient`，用带业务含义的构造函数（如 `NewAMap`）并提前配置 base URL、公共 query、超时、User-Agent，通过 `bootstrap.Build` 注入 service，不要在 service 里创建 client。

## Nominatim 兼容代理
- 路由：`/api/nominatim/`、`/status`、`/status.php`、`/health`、`/search`、`/search.php`、`/reverse`、`/reverse.php`。
- 为保持 Nominatim 兼容，这组接口是统一响应封装的例外：成功返回 Nominatim 风格原始 JSON（或 status 纯文本/官方 JSON），错误返回单字段 `{"error":"人类可读信息"}`，不要让 controller 套 `{st,msg,data}`。
- 状态码按官方文档：参数错误 `400`，逆地理编码无结果 `404`（`{"error":"Unable to geocode"}`），服务端/上游错误 `500`。响应带 `Cache-Control: public, max-age=300`。
- `/status` 默认返回纯文本 `OK`；`?format=json` 返回 `{"status":0,"message":"OK","data_updated":"","software_version":"oyasumi","database_version":""}`。
- service 层通过 preconfigured `req.Client` 直接 `s.client.R().SetContext(ctx).SetQueryParams(map[string]string{...}).Get("/place/text")` 等相对路径调用高德，不封装 `amapGet`，不伪造上游错误响应。

## 高德瓦片代理
- 路由：`GET /api/amap-tile/:style/:z/:x/:y`（也支持 `/api/amap-tile?style=&z=&x=&y=`）。
- `style` 支持 `std`、`sat`、`webrd`、`webst`、`road`、`traffic`；底图 + 路网 + 路况按 source-over alpha 混合后统一输出 `image/png`。
- 瓦片客户端用 `httpclient.NewAMapTile()` 注入 `AMapTileService`；底图拉取失败由 controller 返回 `errs.InternalErr`，叠加层失败跳过，底图解码失败时 service 返回 `(nil, nil)`、controller 返回 `errs.InternalErr`；样式/坐标错误返回 `errs.ParamErr`。
- 含 `traffic` 的瓦片 `Cache-Control: public, max-age=60`，否则 `public, max-age=86400`，并带 `Access-Control-Allow-Origin: *`。

## 工具类第三方接口（tools）
- 接口来源：https://github.com/vv314/quotes 。
- 同一套 `controller.DailyController` + `service.ToolsService` 承载每日内容类第三方工具 API，统一走 `{st,msg,data}`；路由通过 `r.Group("/daily")` 挂载，controller 方法名与末级路径一致（`Poem` / `Quote`）：
  - `GET /api/daily/poem`：每日诗词（今日诗词高级 JSON 接口）；Token 保存在 `service/tools.go` 的 `jinrishiciToken` 常量中，请求时带 `X-User-Token`，不暴露 Token 接口。响应精简为 `content`、`title`、`dynasty`、`author`、`full_content`、`translation`、`cache_at`（解析后按 `time.DateTime` 格式化字符串）。
  - `GET /api/daily/quote`：每日一句（扇贝单词每日一句）。响应精简为 `content`、`author`、`assign_date`、`translation`、`share_img_urls`（仅保留第一张）。
  - 路由命名不暴露第三方出处，按业务语义命名。
- 这类只有一个接口的第三方服务统一用 `httpclient.NewSimple()` 通用客户端（仅配置超时和 UA），完整 URL、专用请求头和响应解析放在 `service/tools.go` / `tools_model.go`。
- 后续接入同类单接口工具时，在 `ToolsService`、`DailyController` 中追加方法和路由即可。

## MCP
- controller 层有两个独立接口：`controller.HTTPController`（`Register(fiber.Router)`，挂到 `/api` 分组）和 `controller.MCPController`（`RegisterMCP(*mcp.Server)`，供 `/mcp` 使用）。每个 controller 按需实现，业务逻辑共用一份。
- `bootstrap.App.Register(controllers ...any)` 按类型断言自动分流注册，controller 不需要关心前缀或挂载方式。
- MCP 传输由独立组件 `internal/mcpserver` 提供，使用官方 `github.com/modelcontextprotocol/go-sdk`，无状态 Streamable HTTP（`Stateless: true, JSONResponse: true`，GET/DELETE 返回 405），由 `bootstrap.App` 直接挂在根路由 `/mcp`，不经过 `/api` 分组和统一响应封装。
- 目前已接入 `ping` tool（`HealthController`，与 `GET /api/ping` 共用逻辑）；Nominatim、瓦片等暂未接入 MCP tools。

## 日志
- 启动时调用一次 `logger.Init`；之后统一用 `logger.WithContext(ctx)`（不要用 logrus 默认 logger），以携带 `request_id`。
- 日志使用自定义彩色 TextFormatter，固定格式，不按环境切换。
- 中间件顺序：requestid → 自定义 logger → recover；`server.go` 中 `PassLocalsToContext: true` 是 `request_id` 进入 context 的前提。
