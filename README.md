# Bluebell 社区

Bluebell 是一个用 Go、Gin、MySQL 和 Redis 实现的社区网站。游客可以浏览社区、查看帖子并切换时间或热度排序，注册登录后可以发帖、赞成、反对或取消投票。首页使用原生 HTML、CSS 和 JavaScript，随 Go 二进制一起发布。

## Docker Compose 部署

在项目根目录执行，先将环境模板复制为本地文件，再填入两个数据库密码和至少 32 字节的随机 JWT 密钥。

```powershell
Copy-Item deploy/compose.env.example deploy/compose.env
notepad deploy/compose.env
docker compose --env-file deploy/compose.env up --build --wait -d
docker compose --env-file deploy/compose.env ps
```

默认访问 [社区首页](http://127.0.0.1:8081/) 和 [Swagger](http://127.0.0.1:8081/swagger/index.html)。端口冲突时修改 `BLUEBELL_PORT`。Compose 将 MySQL、Redis 和应用放到内部网络，Nginx 在宿主机的回环地址接收请求。首次使用新的 MySQL 数据卷时会创建表并初始化社区。Redis 使用 AOF，MySQL 和 Redis 都用命名卷保存数据。

日常停止可运行 `docker compose --env-file deploy/compose.env down`，它会保留数据卷。要查看日志可使用 `docker compose --env-file deploy/compose.env logs app`，应用文件日志位于容器的 `/app/logs`。

## 本地开发

1. 安装 Go，并准备可连接的 MySQL 和 Redis。
2. 创建 `bluebell` 数据库，导入 `models/create_table.sql`。
3. 根据 `config.yaml` 设置地址。可以复制 `.env.example` 为 `.env` 并填写凭据。若开发环境省略 JWT 密钥，进程会生成一次性的密钥，重启后需要重新登录。
4. 执行 `go run .`，打开首页。也可用 `go run . -config 其他配置.yaml` 指定配置。

已有帖子如果缺少 Redis 社区索引，可在维护时执行 `go run . -reindex-posts`。该命令按 MySQL 主键分批补建索引，已存在的热度保留。容器部署也可以执行 `docker compose --env-file deploy/compose.env exec app bluebell -reindex-posts`。

## 接口与数据流

| 方法 | 路径 | 登录要求与说明 |
| --- | --- | --- |
| POST | `/api/v1/signup` | 注册账号 |
| POST | `/api/v1/login` | 返回 JWT |
| GET | `/api/v1/community`、`/api/v1/community/:id` | 浏览社区 |
| GET | `/api/v1/posts` | MySQL 发布时间分页 |
| GET | `/api/v1/posts2` | Redis 全站或社区内排序，支持 `page`、`page_size`、`community_id`、`order=time|score` |
| GET | `/api/v1/post/:id` | 查询帖子详情 |
| POST | `/api/v1/post` | 登录后发布，返回字符串类型的帖子 ID |
| POST | `/api/v1/vote` | 登录后投票，JSON 中的 `post_id` 和 `direction` 使用字符串 |

业务接口采用 `code/msg/data` 格式，`1000` 表示成功，限流响应使用 HTTP 429。登录接口返回的 JWT 放在 `Authorization: Bearer <JWT>` 请求头。帖子 ID 和作者 ID 在 JSON 中为字符串，供网页安全处理大整数。

发帖先存 MySQL，再登记 Redis。Redis 用两个全站 ZSET 维护时间和热度，用每社区的 Set 记录成员。社区列表用 `ZINTERSTORE` 保留榜单分数后分页，通过 MySQL 补齐详情，并用 Pipeline 批量统计赞成票。投票期限为七天，冲突时重读旧票再提交。Redis 的热度和投票原始记录需要数据卷或备份，补建索引命令只恢复索引，无法恢复丢失的投票。

## 测试与诊断

```powershell
go test ./...
go vet ./...
node scripts/smoke.mjs http://127.0.0.1:8081
```

冒烟脚本会创建账号和帖子，应在单独的开发数据库运行。修改接口 Swagger 注释后，执行 `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -o docs` 更新生成文档。

`limits` 控制每条写入路由各自的令牌桶。默认每秒补充 5 个令牌，最多容纳 12 个。开发时可将 `app.pprof_port` 设置为独立端口，例如 `6060`，从本机访问 `http://127.0.0.1:6060/debug/pprof/`。生产容器配置默认关闭诊断端口。
