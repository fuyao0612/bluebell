# Bluebell

Bluebell 是一个用 Go 和 Gin 编写的 Web 后端学习项目。目前包含健康检查、用户注册和登录，适合用来理解 HTTP 请求如何经过路由、控制器和业务层，最终读写 MySQL。

- **HTTP 服务**使用 Gin 注册路由、绑定 JSON 参数并校验字段。业务接口统一返回 `code`、`msg` 和 `data`。
- **用户管理**使用 sqlx 读写 MySQL。注册时由 Sonyflake 生成业务用户 ID，登录时按用户名查询并校验密码。
- **应用配置和日志**使用 Viper 读取 YAML，Zap 记录应用和请求日志，Lumberjack 负责日志轮转。服务启动时会探测 MySQL 和 Redis，收到退出信号后会等待正在处理的 HTTP 请求结束。

## 本地运行

### 1. 准备环境

安装满足 [go.mod](go.mod) 要求的 Go 工具链（当前为 Go 1.26.10），并启动可连接的 MySQL 和 Redis。当前注册和登录只读写 MySQL，Redis 客户端在启动时仍需通过连接探测。

在项目根目录打开 PowerShell。

```powershell
go version
go mod download
```

### 2. 创建数据库和用户表

在 MySQL 客户端或 GoLand 的数据库控制台中创建数据库。

```sql
CREATE DATABASE IF NOT EXISTS bluebell CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
USE bluebell;
```

首次运行时，从 [models/create_table.sql](models/create_table.sql) 复制并执行 `CREATE TABLE` 语句。文件开头的 `use bluebell` 缺少分号，这一步已经在上面单独执行。应用使用的 MySQL 账号需要有权限查询和插入 `bluebell.user` 表。

### 3. 设置连接配置

核对 [config.yaml](config.yaml)，将连接地址、端口和账号改成你本机的实际值。

| 配置项 | 默认值及用途 |
| --- | --- |
| `app.port`、`app.mode` | 端口为 `8081`，运行模式为 `dev`。也支持 `test` 和 `prod`。 |
| `app.start_time`、`app.machine_id` | 用于生成用户 ID。起始日期采用 `YYYY-MM-DD`，多个实例应使用不同的机器编号。 |
| `mysql` | MySQL 地址为 `127.0.0.1:3306`，账号为 `root`，数据库为 `bluebell`。 |
| `redis` | Redis 地址为 `127.0.0.1:6379`，使用逻辑库 `0`。 |
| `log` | 日志级别为 `debug`，文件为 `web_app.log`。 |

如果还没有 `.env`，从模板复制一份。

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
```

在 `.env` 中填写 `APP_MYSQL_PASSWORD` 和 `APP_REDIS_PASSWORD`。Redis 无密码时可以留空。密码读取顺序为 **进程环境变量 → 与 YAML 同目录的 `.env` → YAML**，显式设置的空字符串也会覆盖低优先级值。实际密码应保存在本地 `.env` 或进程环境中。

### 4. 启动并检查

```powershell
go run .
```

默认从当前工作目录读取 `config.yaml`。需要指定其他配置文件时，可运行 `go run . -config .\config.yaml`。修改配置后重启生效。

另开一个终端检查服务。

```powershell
curl.exe -i http://127.0.0.1:8081/ping
```

预期返回 `200 OK`，响应体为纯文本 `ok`。在运行窗口按 `Ctrl+C` 后，服务最多等待正在处理的请求五秒，再关闭连接和日志文件。

## 接口示例

下表的方法与当前 [路由注册](routes/routes.go) 一致。注册和登录会从请求体读取 JSON。在 Postman 中选择 **GET**，打开 **Body → raw → JSON**，再粘贴对应示例。

| 方法 | 路径 | 请求体 | 用途 |
| --- | --- | --- | --- |
| GET | `/ping` | 无 | 检查 HTTP 服务能否响应 |
| GET | `/signup` | `username`、`password`、`re_password` | 注册用户 |
| GET | `/login` | `username`、`password` | 校验登录凭据 |

### 注册

向 `http://127.0.0.1:8081/signup` 发送请求。三个字段都必填，且 `re_password` 必须与 `password` 一致。

```json
{
  "username": "bluebell_demo",
  "password": "demo-pass-123",
  "re_password": "demo-pass-123"
}
```

### 登录

向 `http://127.0.0.1:8081/login` 发送请求，使用刚注册的用户名和密码。

```json
{
  "username": "bluebell_demo",
  "password": "demo-pass-123"
}
```

注册和登录成功时，当前实现都返回以下 JSON。登录接口目前只校验凭据。

```json
{
  "code": 1000,
  "msg": "success",
  "data": 1000
}
```

业务响应使用 HTTP `200 OK`，需要结合 JSON 中的 `code` 和 `msg` 判断结果。比如顺序提交两次相同的注册请求，第二次会返回 `1002` 和「用户名已存在」。登录凭据校验失败会返回 `1004` 和「用户名或密码错误」。

当前密码存储实现会把原始密码字节和 MD5 摘要一起编码成十六进制字符串，原始密码可从中还原。此版本仅用于本地学习，请使用示例密码。

## 源码导读

用户请求从 `routes` 进入 `controllers`，再由 `logic` 调用 `dao/mysql`。如果要加一个业务接口，可以从 [routes.Setup](routes/routes.go) 开始，找到对应路由绑定的处理器。

| 路径 | 职责 |
| --- | --- |
| [main.go](main.go) | 加载配置，初始化依赖，启动 HTTP 服务并管理关机 |
| [routes/](routes/) | 注册路由，挂载请求日志和 panic 恢复中间件 |
| [controllers/](controllers/) | 绑定和校验请求参数，调用业务层，构造统一响应 |
| [logic/](logic/) | 编排注册和登录流程 |
| [dao/mysql/](dao/mysql/) | 初始化 sqlx 连接池，查询和写入用户表 |
| [dao/redis/](dao/redis/) | 初始化 Redis 客户端并探测连接 |
| [models/](models/) | 定义请求参数、用户模型和建表 SQL |
| [settings/](settings/)、[logger/](logger/) | 加载配置，初始化日志和文件轮转 |
| [pkg/snowflake/](pkg/snowflake/) | 封装 Sonyflake 用户 ID 生成器 |

## 日志与排查

开发模式下，Zap 日志从 `debug` 级别起同时可在终端查看，文件输出由 `log.level` 控制。默认文件 `web_app.log` 使用控制台编码格式，相对路径以进程工作目录为准。

```powershell
Get-Content web_app.log -Tail 30
go test ./...
```

| 现象 | 检查位置 |
| --- | --- |
| 启动时报 `Unknown database` 或 `Access denied` | 核对 `mysql.dbname`、账号权限和密码覆盖顺序。 |
| 启动时报 Redis 连接错误 | 检查 Redis 是否已启动，以及 `redis.host`、`redis.port` 和密码是否匹配。 |
| Postman 返回 `404` | 核对请求方法、端口和路径，例如 `GET /signup`。 |
| 注册返回 `1001` | 检查 JSON 的字段名、空值，以及两次密码是否一致。 |
| 注册返回 `1005` | 在终端或 `web_app.log` 搜索「注册失败」，查看记录的底层错误。 |