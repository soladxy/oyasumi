# AGENTS.md

## 技术栈
- Go 1.27、Fiber v3、logrus、`joho/godotenv`、PostgreSQL、GORM + `gorm.io/gen`、`imroc/req/v3`。
- 仓库没有 README、CI、linter；提交前至少跑 `go build ./... && go vet ./... && go test ./...`。

## 常用命令
- 本地运行：`make run`（会以 `DB_HOST=127.0.0.1` 覆盖 `.env`；`.env` 里的 `postgres` 是给 compose 用的）。
- 构建：`make build`（产物 `bin/oyasumi`）。
- 生成 GORM 代码：`make gen`，需连接真实 PostgreSQL；输出 `internal/repository/query`、`internal/repository/model`，不要手改生成物。
- 测试：`make test`（即 `go test ./...`）。
- 容器：`make up` / `make down`；app 暴露 18848，容器内 `HTTP_ADDR=:18848`。

## 启动与配置
- `bootstrap.Build` 启动时连接并 ping PostgreSQL（不可达直接退出），随后在事务内执行 `database.Migrate` 初始化表结构；失败直接退出。`DB_HOST`、`DB_USER`、`DB_NAME`、`MCP_TOKEN` 必填，配置校验在 `internal/config/config.go`。
- `.env` 由 `godotenv.Load()` 加载，不覆盖已存在的进程环境变量；Makefile 靠这一点覆盖 `DB_HOST`。环境变量与默认值通过 `github.com/BoRuDar/configuration/v5` 的 `env`/`default` struct tag 注入（`FromEnvAndDefault[Config]()`），`Load` 后再做去空格、小写化和 `validate`。
- `docker-compose.yml` 的 app 服务通过 `env_file: .env` 注入应用配置（`.env` 同时被 compose 用于端口/postgres 的 `${VAR:-default}` 插值）；仓库提供 `.env.example` 模板，`.env` 不入库。
- compose 中 app 和 postgres 均配置 `TZ`（默认 `Asia/Shanghai`），postgres 还通过 `command` 传 `-c timezone=${TZ:-Asia/Shanghai}`，使已有数据卷的数据库会话时区也为东八区；`TIMESTAMPTZ` 底层仍按 UTC 存储时间点，仅显示/会话时区变化。
- 建表/索引 SQL 统一维护在 `internal/pkg/database/schema.sql`，通过 `go:embed` 打包进二进制，应用启动时自动执行（`make gen` 前也会执行），不使用 GORM `AutoMigrate`、不依赖 `docker-entrypoint-initdb.d` 或额外迁移容器；新增/修改 SQL 必须追加为幂等语句（如 `CREATE TABLE IF NOT EXISTS`、`CREATE INDEX IF NOT EXISTS`、`INSERT ... WHERE NOT EXISTS`），以兼容已有数据卷重复部署。
- 高德 Key 写在 `internal/pkg/httpclient/client.go` 的 `amapKey` 常量中，不走环境变量/配置。

## 架构与约定
- 包结构：`internal/{bootstrap,config,controller,repository,service}` 为业务与装配模块；`internal/pkg/{database,errs,httpclient,logger,mcpserver,middleware,server,web}` 为基础设施（数据库连接、错误与响应、HTTP 客户端、日志、MCP 服务、中间件、HTTP 服务、请求适配、统一响应与包装）。
- 入口 `cmd/server/main.go` → `internal/bootstrap.Build`（`deps.go` 手动装配）→ `App.Run`。
- `App.Run` 按接口把 controller 分别注册到 `/api`（`HTTPController.Register`）和 `/mcp`（`MCPController.RegisterMCP`）；controller 的 `Register` 内使用相对路径（health 为 `/ping`，nominatim 为 `/nominatim`）。新增 controller 按需实现 `Register` / `RegisterMCP` 并在 `bootstrap.Build` 注册。
- 分层：`controller` → `service` → `repository`（接口）→ 生成的 `query`/`model`。repository 查询通过 `.WithContext(ctx)` 传上下文。
- controller 负责参数解析/校验、HTTP 状态码和响应格式；service 只返回模型和标准 `error`（`errors.New`/`fmt.Errorf`），不要定义 HTTP 状态码或自定义 error 类型；正常“无结果”返回 `(nil, nil)`。
- 同包模型放 `xxx_model.go`（下划线，不用 `.model.go`）。
- 普通接口统一走 `internal/pkg/web`（`{st,msg,data}`，成功 `st=0`），handler 返回 `internal/pkg/errs` 的 `*errs.Error`，由 Fiber error handler 转换；不要手写临时错误 JSON。
- HTTP 客户端统一放 `internal/pkg/httpclient`，用带业务含义的构造函数（如 `NewAMap`）从 `newClient()` 起步并提前配置 base URL、公共 query、超时、User-Agent，通过 `bootstrap.Build` 注入 service，不要在 service 里创建 client。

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

## 请求统计（stats）
- 中间件 `middleware.RequestRecorder` 在 `bootstrap.Build` 通过 `App.Use` 挂载，位于 `requestid` 之后、访问日志之前；请求处理结束后在 defer 中启动 goroutine 异步调用 `service.RequestLogService.Record`，不阻塞响应；使用 `context.WithoutCancel` 加 2 秒超时，写入失败只记录 error 日志，进程异常退出时尚未完成的写入可能丢失。
- 记录的 `path` 优先取匹配路由模板 `c.Endpoint().Path`（如 `/api/amap-tile/:style/:z/:x/:y`），避免路径参数产生大量不同统计项，且不包含 query 参数；未匹配到路由（404/405）时回退到 `c.Path()`。`ip` 使用 `c.IP()`（结合 `server.New` 的代理头配置解析真实客户端 IP）。
- 数据表 `request_stat` 及索引/注释定义在 `internal/pkg/database/schema.sql`，由应用启动时执行内嵌 SQL 自动补齐，不做 `AutoMigrate`。按 `(stat_date, path, ip)` 唯一，`stat_date` 为 `VARCHAR(8)`，格式 `YYYYMMDD`；记录时 PostgreSQL `ON CONFLICT DO UPDATE` 累加 `requests` 并刷新 `updated_at`，`created_at`/`updated_at` 由 GORM 自动维护，不使用数据库触发器。
- `StatsController` 的 HTTP 路由当前在 `Register` 中注释关闭（后续放开时需同时考虑鉴权/访问控制），通过 MCP tools `stats_urls` / `stats_visitors` 暴露查询；`start`/`end` 格式为 `YYYYMMDD`，空表示不限，会校验日期合法且 `start <= end`；`limit` 默认 50、最大 500，`stats_visitors` 支持 `path` 过滤。
- 日期格式统一使用 `internal/pkg/date` 的 `Layout = "20060102"`；`request_stat` 的 GORM 模型/查询由 `make gen` 生成，不要手改。

## 工具类第三方接口（tools）
- 接口来源：https://github.com/vv314/quotes 。
- 同一套 `controller.DailyController` + `service.ToolsService` 承载每日内容类第三方工具 API，统一走 `{st,msg,data}`；路由通过 `r.Group("/daily")` 挂载，controller 方法名与末级路径一致（`Poem` / `Quote`），并通过 `RegisterMCP` 暴露同名语义的 `daily_poem` / `daily_quote` tools：
  - `GET /api/daily/poem`：每日诗词（今日诗词高级 JSON 接口）；Token 保存在 `service/tools.go` 的 `jinrishiciToken` 常量中，请求时带 `X-User-Token`，不暴露 Token 接口。响应精简为 `content`、`title`、`dynasty`、`author`、`full_content`、`translation`、`cache_at`（解析后按 `time.DateTime` 格式化字符串）。
  - `GET /api/daily/quote`：每日一句（扇贝单词每日一句）。响应精简为 `content`、`author`、`assign_date`、`translation`、`share_img_urls`（仅保留第一张）。
  - 路由命名不暴露第三方出处，按业务语义命名。
- 这类只有一个接口的第三方服务统一用 `httpclient.NewSimple()` 通用客户端（仅配置超时和 UA），完整 URL、专用请求头和响应解析放在 `service/tools.go` / `tools_model.go`。
- 后续接入同类单接口工具时，在 `ToolsService`、`DailyController` 中追加方法和路由即可。

## MCP
- controller 层有两个独立接口：`controller.HTTPController`（`Register(fiber.Router)`，挂到 `/api` 分组）和 `controller.MCPController`（`RegisterMCP(*mcp.Server)`，供 `/mcp` 使用）。每个 controller 按需实现，业务逻辑共用一份；`internal/pkg/mcpserver.NewHandler` 只接收 `func(*mcp.Server)` 注册回调，不反向依赖 controller。
- `bootstrap.App.Register(controllers ...any)` 按类型断言自动分流注册，controller 不需要关心前缀或挂载方式。
- MCP 传输由独立组件 `internal/pkg/mcpserver` 提供，使用官方 `github.com/modelcontextprotocol/go-sdk`，无状态 Streamable HTTP（`Stateless: true, JSONResponse: true`，GET/DELETE 返回 405），由 `bootstrap.App` 直接挂在根路由 `/mcp`，不经过 `/api` 分组和统一响应封装。
- `/mcp` 使用静态 Bearer Token 鉴权，Token 来自环境变量 `MCP_TOKEN`（`config.MCP.Token`，启动时必填校验）。通过 Fiber 路由中间件链挂载：`a.http.All("/mcp", middleware.BearerAuth(a.cfg.MCP.Token), adaptor.HTTPHandler(mcpserver.NewHandler(...)))`；`middleware.BearerAuth` 基于 Fiber 内置 `keyauth` 校验 `Authorization: Bearer <MCP_TOKEN>`（SHA-256 摘要常量时间比较），不通过时返回 401 和 RFC 6750 `WWW-Authenticate`；`/api` 接口不受此鉴权影响。
- 每个接口的请求参数定义为 controller 包内的请求结构体，实现方法统一为 `func(context.Context, *XxxRequest) (T, error)`，不依赖 Fiber；无请求参数时使用 `*web.EmptyRequest`。
- `Register` 使用 `web.WrapHTTP`（统一 `{st,msg,data}` 响应）或 `web.WrapHTTPRaw`（输出 `web.RawResponse` 的状态码/响应头/响应体，用于 Nominatim、瓦片），内部通过 `c.Bind().All(req)` 按 `query`/`uri`/`header` 等 binding tag 绑定请求；`RegisterMCP` 使用 `web.WrapMCP`，由 MCP SDK 按结构体 `json` tag 自动解析并校验参数，并通过 `web.OutputSchema[T]()` 将可空字段规范为单类型 `anyOf` 分支（避免 `type` 数组以兼容更多客户端），返回结构化结果（`content` JSON 文本 + `structuredContent`）。
- `HealthController` 暴露 `ping` tool（与 `GET /api/ping` 共用逻辑）；`DailyController` 暴露 `daily_poem`、`daily_quote` tool（与 HTTP 每日接口共用逻辑）；`StatsController` 暴露 `stats_urls`、`stats_visitors` tool（其 HTTP 路由目前注释关闭）。Nominatim、瓦片等暂未接入 MCP tools。

## 日志
- 启动时调用一次 `logger.Init(cfg.Log)`；之后统一用 `logger.WithContext(ctx)`（不要用 logrus 默认 logger），以携带 `request_id`。
- 日志始终输出到 stdout（带颜色）；`LOG_FILE` 非空时通过 logrus hook + `lestrrat-go/file-rotatelogs` 写入本地文件，文件内容使用无颜色格式（`File` 留空可禁用）。默认 `logs/oyasumi.log`（符号链接指向当天文件），按天切割为同目录 `oyasumi-YYYY-MM-DD.log`，保留 7 天；docker-compose 挂载 `logs` 卷到 `/app/logs`。
- 日志使用自定义彩色 TextFormatter，固定格式，不按环境切换；字段 key（含 `msg`）蓝色（ANSI 颜色序列）、value 保持默认色并原样输出（不再用 `strconv.Quote` 加外层引号，JSON 可直接阅读/复制），仅用 `lineEscaper` 把 `\n`/`\r`/`\t` 转为字面 `\n`/`\r`/`\t` 保证单行日志；注意由于 value 可能含裸空格，外部脚本解析不宜按空格切分。
- 不做框架内部日志桥接（不接管 Fiber `fiber/log`、fasthttp、`req.SetLogger`、MCP SDK `slog.Logger`），避免适配器代码和伪造 `Caller` 的维护成本；因此 MCP SDK 内部日志按 SDK 默认被 `slog.DiscardHandler` 丢弃，Fiber/fasthttp/req 内部日志保持各自默认行为。需要看到统一格式的是业务侧日志：access、recover/ErrorHandler、GORM trace 和 httpclient 出站日志。
- 中间件顺序：requestid → RequestRecorder → 自定义 logger → recover；全局中间件在 `bootstrap.Build` 中通过 `App.Use` 挂载，`server.New()` 只创建 Fiber 实例和配置（不注册中间件）。`server.go` 中 `PassLocalsToContext: true` 是 `request_id` 进入 context 的前提。
- 接口 access 日志（`internal/pkg/middleware/logger.go`）：字段含 `method`、`path`、`query`（经 `logger.QueryForLog` URL 解码，非空时记录）、`status`、`latency_ms`、`ip`、`req_body`/`resp_body`（仅可读文本内容非空时）；二进制/图片/流（如瓦片 PNG、`application/octet-stream`、SSE）等非文本内容直接省略，单个 body 最长记录 4KB 后截断。
- HTTP 客户端出站日志（`internal/pkg/httpclient/client.go` + `logger.go`）：所有客户端构造函数都基于 `newClient()`（`req.C().OnAfterResponse(logResponse)`）继续配置，日志回调为 `logResponse`，消息为 `httpclient`，字段含 `method`、脱敏并解码 query 后的 `url`（`key`/`token` 等 query 替换为 `***`）、`status`、`latency_ms`、可读时的 `req_body`/`resp_body`（回调返回 `nil`，不覆盖 `resp.Err`），`resp.Err != nil` 时带 `err`；同样省略非文本 body、单 body 截断 4KB，并复用请求上下文里的 `request_id`。新增客户端实例同样从 `newClient()` 起步。
- 可读 body 判定统一走 `logger.BodyForLog`（UTF-8 有效 + JSON/text/form/xml/yaml/javascript 等 content-type，或 content-type 为空时 `http.DetectContentType` 嗅探为文本）；日志不记录请求/响应 header，避免泄露 `Authorization`、`X-User-Token`。
