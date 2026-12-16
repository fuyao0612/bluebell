# 声明任务目标，避免同名文件影响执行。
.PHONY: all run gotool

all: gotool run

# 格式化并静态检查根目录的 Go 包。
gotool:
	go fmt ./
	go vet ./

run:
	go run .
