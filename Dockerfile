# 先用 Go 镜像编译，再只把运行所需的文件复制到较小的基础镜像。
FROM golang:1.26-alpine AS build
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/bluebell .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S bluebell && adduser -S -G bluebell bluebell \
    && mkdir -p /app/logs && chown bluebell:bluebell /app/logs
WORKDIR /app
COPY --from=build /out/bluebell /usr/local/bin/bluebell
COPY deploy/config.yaml /app/config.yaml
USER bluebell
EXPOSE 8081
ENTRYPOINT ["bluebell"]
CMD ["-config", "/app/config.yaml"]
