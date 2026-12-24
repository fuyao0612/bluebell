// 主包生成可执行程序，Go 运行时从此包的 main 函数进入。
package main

import (
	"bluebell/pkg/jwt"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bluebell/dao/mysql"
	"bluebell/dao/redis"
	"bluebell/logger"
	"bluebell/logic"
	"bluebell/pkg/snowflake"
	"bluebell/routes"
	"bluebell/settings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// @title Bluebell API
// @version 1.0
// @description Bluebell 社区项目的接口文档
// @BasePath /api/v1
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description 请输入 Bearer 加一个空格，再填登录接口返回的 JWT
func main() {
	// 注册 -config 参数。String 返回字符串指针
	configPath := flag.String(
		"config",      // 命令行参数名，使用时写 -config
		"config.yaml", // 没有传参数时使用的默认值
		"YAML 配置文件路径", // 帮助说明，运行时加 -h 可以看到
	)

	reindex := flag.Bool("reindex-posts", false, "为旧帖补建 Redis 排序和社区索引")
	// 解析命令行后，configPath 指向的值才会反映用户传入的路径。
	flag.Parse()

	// 解引用取得实际路径并运行服务
	if err := run(*configPath, *reindex); err != nil {
		// 输出到 stderr
		fmt.Fprintln(os.Stderr, err)
		// 用非零退出码告诉终端或服务管理器本次运行失败。os.Exit 会直接结束进程。
		os.Exit(1)
	}
}

// run 装配配置、日志、数据库和 HTTP 服务，并管理它们的生命周期。
func run(configPath string, reindex bool) (runErr error) {
	// 创建一个上下文，当程序收到中断信号或 SIGTERM 信号时，取消这个上下文。
	stopCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	// run 退出时解除信号订阅并释放上下文关联资源
	defer stop()

	// 调用 settings.Load 读取 configPath
	cfg, err := settings.Load(configPath)
	if err != nil {
		return err
	}

	// 根据项目自定义的模式值配置 Gin。
	switch cfg.App.Mode {
	case "dev":
		// 开发模式允许 Gin 输出路由注册和调试信息。
		gin.SetMode(gin.DebugMode)
	case "test":
		// 测试模式减少 Gin 自身的调试输出。
		gin.SetMode(gin.TestMode)
	case "prod":
		// 生产模式使用 Gin 的 ReleaseMode，关闭开发模式提示。
		gin.SetMode(gin.ReleaseMode)
	default:
		// 拒绝未识别的模式。%q 会用引号标出原始值，空字符串也容易辨认。
		return fmt.Errorf("无效的 app.mode %q，应为 dev、test 或 prod", cfg.App.Mode)
	}

	// 只传日志配置。返回值依次是可复用的日志器、文件清理函数和初始化错误。
	log, closeLog, err := logger.New(cfg.Log, cfg.App.Mode == "dev")
	if err != nil {
		return fmt.Errorf("初始化日志: %w", err)
	}
	// 用命名返回值 runErr 接收最终结果。defer 在返回前合并关日志的错误，保留原有运行错误。
	defer func() {
		runErr = errors.Join(runErr, closeLog())
	}()

	restoreGlobals := zap.ReplaceGlobals(log)
	defer restoreGlobals()

	// 初始化 mysql 包共用的连接池，后续业务查询直接复用。
	if err := mysql.Init(stopCtx, cfg.MySQL); err != nil {
		return fmt.Errorf("初始化 MySQL: %w", err)
	}

	// 只有连接池初始化成功后，才登记退出时的清理操作。
	defer func() {
		if err := mysql.Close(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("关闭 MySQL: %w", err))
		}
	}()

	// 创建 Redis 客户端并验证 PING
	if err := redis.Init(stopCtx, cfg.Redis); err != nil {
		return fmt.Errorf("初始化 Redis: %w", err)
	}

	defer func() {
		if err := redis.Close(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("关闭 Redis: %w", err))
		}
	}()

	// 维护命令只需要 MySQL 和 Redis，完成后按同一退出路径释放连接池。
	if reindex {
		count, err := logic.ReindexPosts(stopCtx)
		log.Info("重建帖子索引", zap.Int64("processed", count))
		if err != nil {
			return fmt.Errorf("重建帖子索引: %w", err)
		}
		return nil
	}

	// 注册请求需要生成用户 ID，启动阶段先配置共享生成器。
	if err := snowflake.Init(cfg.App.StartTime, cfg.App.MachineID); err != nil {
		return fmt.Errorf("初始化 Snowflake: %w", err)
	}

	// 将 YAML 中以小时配置的有效期转换成 JWT 使用的时长。
	if err := jwt.Init(time.Duration(cfg.Auth.JWTExpire)*time.Hour, cfg.Auth.JWTSecret, cfg.App.Mode == "prod"); err != nil {
		return fmt.Errorf("初始化 JWT: %w", err)
	}

	// 监听独立的本机端口，避免从公开业务路由访问调试信息。
	if cfg.App.PprofPort != 0 {
		profileAddr := fmt.Sprintf("127.0.0.1:%d", cfg.App.PprofPort)
		profileListener, err := net.Listen("tcp", profileAddr)
		if err != nil {
			return fmt.Errorf("监听 pprof: %w", err)
		}
		profiler := &http.Server{
			Handler: routes.ProfilingHandler(), ReadHeaderTimeout: 5 * time.Second,
		}
		defer profiler.Close()
		go func() {
			if err := profiler.Serve(profileListener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Error("运行 pprof 失败", zap.Error(err))
			}
		}()
		log.Info("pprof 已启用", zap.String("addr", profileAddr))
	}

	// 创建标准库 HTTP Server。结构体只保存设置，实际绑定端口在下面执行。
	srv := &http.Server{
		// ":端口"
		Addr: fmt.Sprintf(":%d", cfg.App.Port),
		// Gin 引擎实现 http.Handler，路由和应用入口共用日志器。
		Handler: routes.Setup(log, cfg.Limits),
		// 限制读取完整请求头的时间，避免客户端长期占着连接只发送少量头部数据。
		ReadHeaderTimeout: 5 * time.Second,
		// 限制 keep-alive 连接在两次请求之间可以空闲多久。
		IdleTimeout: 60 * time.Second,
	}

	// 先同步绑定端口，确保启动日志与实际监听状态一致。
	// 按配置绑定 TCP 地址。成功返回可用于接收连接的 listener。
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		// 记录尝试绑定的地址并保留底层错误。已创建的依赖会通过 defer 释放。
		return fmt.Errorf("监听 HTTP 地址 %s: %w", srv.Addr, err)
	}
	defer listener.Close()
	// 端口已经绑定才写启动日志，并把应用名和实际监听地址作为独立 JSON 字段。
	log.Info("HTTP 服务开始监听", zap.String("app", cfg.App.Name), zap.String("addr", listener.Addr().String()))

	// 进入 HTTP 生命周期，直到收到停止信号或 Serve 返回才继续。
	if err := serve(stopCtx, srv, listener); err != nil {
		return err
	}
	// serve 无错误返回后记录关机完成，此时日志句柄仍由 run 持有。
	log.Info("HTTP 服务已关闭")
	return nil
}

// serve 接收监听错误或停止信号。停止时先等待请求完成，再把控制权交回 run 清理依赖。
func serve(stopCtx context.Context, srv *http.Server, listener net.Listener) error {
	// Serve 在独立 goroutine 接收请求。缓冲通道允许它先退出再由调用方收取结果。
	// 缓冲大小为 1，只需要传递一次 Serve 的最终结果。
	serveErr := make(chan error, 1)
	// Serve 会阻塞等待请求，因此放入独立 goroutine，当前 goroutine 可以同时等待停止信号。
	go func() {
		// 在已有监听器上开始处理请求，结束时把 Serve 返回的错误发送给等待方。
		serveErr <- srv.Serve(listener)
	}()

	// select 同时等待服务自身退出和外部停止信号。任一事件到达即可继续。
	select {
	// 处理 Serve 在收到停止通知前已经返回的情况。
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			// 其他错误属于运行故障，附加阶段后向上传递。
			return fmt.Errorf("运行 HTTP 服务: %w", err)
		}
		return nil
	// 接收到停止信号后，该上下文的 Done 通道关闭。跳出 select 进入关机流程。
	case <-stopCtx.Done():
	}

	// 停止信号对应的上下文已经取消，给正在处理的请求单独留出五秒。
	// 用仍有效的 Background 派生新的五秒上下文。若从 stopCtx 派生，关机会立即收到取消。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// 无论关机成功还是失败，都释放这次超时上下文的计时器。
	defer cancel()
	// Shutdown 关闭监听器和空闲连接，再等待活跃请求结束，最多等待到 ctx 的截止时间。
	if err := srv.Shutdown(ctx); err != nil {
		// 优雅关机失败后用 Close 关闭剩余连接，并把两个操作可能产生的错误一起返回。
		return fmt.Errorf("关闭 HTTP 服务: %w", errors.Join(err, srv.Close()))
	}

	// 即使停止信号与监听故障同时发生，也保留 Serve 的真实错误。
	// Shutdown 完成后读取 goroutine 的结果，同时确认 Serve 已经返回。
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		// 遇到真实监听故障时仍然返回错误，避免它被恰好到来的停止信号掩盖。
		return fmt.Errorf("运行 HTTP 服务: %w", err)
	}
	// 活跃请求已结束，Serve 也以正常关闭的状态返回。
	return nil
}
