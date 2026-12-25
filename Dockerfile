# 先用 Go 镜像编译，再只把运行所需的文件复制到较小的基础镜像。
# 构建阶段提供 Go 编译器，后续通过 AS build 引用该阶段。
FROM golang:1.26-alpine AS build
# 下面的 COPY 和 RUN 都以 /build 为当前目录。
WORKDIR /build
# 先复制依赖清单，源码变化时可以复用下载依赖的构建缓存。
COPY go.mod go.sum ./
# 按 go.mod 下载依赖，并使用 go.sum 校验内容。
RUN go mod download
# 复制构建上下文中未被 .dockerignore 排除的项目文件。
COPY . .
# 禁用 CGO，避免程序依赖构建阶段的 C 运行库。-trimpath 去除构建路径，-o 指定产物。
RUN CGO_ENABLED=0 go build -trimpath -o /out/bluebell .

# 开启独立的运行阶段。最终镜像从这里开始组装。
FROM alpine:3.23
# 安装 HTTPS 根证书和时区数据，创建低权限账号与可写日志目录。
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S bluebell && adduser -S -G bluebell bluebell \
    && mkdir -p /app/logs && chown bluebell:bluebell /app/logs
# 以 /app 为运行目录，相对日志路径 logs/bluebell.log 从这里解析。
WORKDIR /app
# 从构建阶段取可执行文件，放到 PATH 中的 /usr/local/bin。
COPY --from=build /out/bluebell /usr/local/bin/bluebell
# 将容器专用配置放入运行目录，数据库地址使用 Compose 服务名。
COPY deploy/config.yaml /app/config.yaml
# 其后的启动命令以 bluebell 用户身份运行。
USER bluebell
# 声明应用容器监听的端口，宿主机入口由 Compose 的 nginx 服务发布。
EXPOSE 8081
# 容器启动时执行 bluebell。使用数组形式直接启动进程，使其接收停止信号。
ENTRYPOINT ["bluebell"]
# 默认把配置文件路径传给 bluebell，调用者可提供其他启动参数。
CMD ["-config", "/app/config.yaml"]
