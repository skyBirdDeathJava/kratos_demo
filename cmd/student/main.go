package main

import (
	"flag"
	"os"
	"student/internal/conf"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	_ "go.uber.org/automaxprocs"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name string // 服务名称
	// Version is the version of the compiled software.
	Version string // 服务版本号
	// flagconf is the config flag.
	flagconf string // 配置文件路径

	id, _ = os.Hostname()
)

func init() { // 初始化配置,加载配置文件config.yaml
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
}

// 创建 Kratos 服务实例 :注册 gRPC 和 HTTP 服务器
func newApp(logger log.Logger, gs *grpc.Server, hs *http.Server) *kratos.App {
	return kratos.New(
		kratos.ID(id),                        // 设置服务ID
		kratos.Name(Name),                    // 设置服务名称
		kratos.Version(Version),              // 设置服务版本
		kratos.Metadata(map[string]string{}), // 设置服务元数据
		kratos.Logger(logger),                // 设置日志
		kratos.Server( // 添加 gRPC 和 HTTP 服务器
			gs,
			hs,
		),
	)
}

func main() {
	flag.Parse()
	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
		"service.id", id,
		"service.name", Name,
		"service.version", Version,
		"trace.id", tracing.TraceID(),
		"span.id", tracing.SpanID(),
	)

	c := config.New( // 创建配置实例
		config.WithSource(
			file.NewSource(flagconf),
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap // 配置文件结构体

	//读取 config.yaml 文件内容，将 YAML 数据自动映射到 protobuf 生成的结构体中，填充 Data_Redis 结构体的各个字段
	//data.NewData() 中使用这些配置值
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	app, cleanup, err := wireApp(bc.Server, bc.Data, logger) // 初始化服务实例
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := app.Run(); err != nil { // 启动服务
		panic(err)
	}
}
