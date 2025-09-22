package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kydenul/log"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	stream "github.com/kydenul/K-SVR/internal/svr/streamable_http"
)

var (
	Logger *log.Log

	httpAddr   = flag.String("http", ":8080", "use Streamable HTTP at this address (default :8080)")
	ConfigPath = filepath.Join(".", "config", "cfg.yaml")
)

func main() {
	fmt.Println("Loading log config from", ConfigPath)

	opt, err := log.LoadFromFile(ConfigPath)
	if err != nil {
		panic(err)
	}
	Logger = log.NewLog(opt)
	defer Logger.Sync()
	Logger.Info("Logger initialized")

	flag.Parse()
	if httpAddr == nil || *httpAddr == "" {
		Logger.Fatal("http address not set")
	}

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "Kyden MCP Service",
			Version: "1.0.0",
		},
		&mcp.ServerOptions{
			Instructions:      "Use this server!",
			CompletionHandler: completeHandler, // Support completions by setting this Handler
		})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "Greet Service",
		Description: "This tool is used to greet a person by name.",
	}, stream.SayHi)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "Ping Service",
		Description: "This tool is used to ping the server to check if it's alive.",
	}, stream.PingPangTool)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "QWheather",
		Description: "This tool is used to get the weather information for a specific location.",
	}, stream.QWeather)

	// Create MCP SSE handler
	mcpHandler := mcp.NewStreamableHTTPHandler(func(request *http.Request) *mcp.Server {
		url := request.URL.Path
		Logger.Infof("Handling request for URL: %s", url)
		switch url {
		case "/api/v1/mcp":
			Logger.Infof("Mapping /api/v1/mcp to Kyden MCP server")
			return server
		default:
			Logger.Warnf("Unknown URL path: %s, returning nil", url)
			return nil
		}
	}, &mcp.StreamableHTTPOptions{
		Stateless: true,
	})

	// Setup Gin router
	r := gin.New()
	// gin.SetMode(gin.ReleaseMode)

	// 使用自定义的日志中间件
	r.Use(ginLoggerMiddleware())
	r.Use(gin.Recovery())

	// Add routes for MCP servers
	r.Any("/api/v1/mcp", gin.WrapH(mcpHandler))

	Logger.Infof("MCP servers serving at %s", *httpAddr)
	if err := r.Run(*httpAddr); err != nil {
		Logger.Fatal("Failed to start server: %v", err)
	}
}

func completeHandler(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
	_ = ctx
	return &mcp.CompleteResult{
		Completion: mcp.CompletionResultDetails{
			Total: 1,
			Values: []string{
				req.Params.Argument.Value + "=> [x]",
			},
		},
	}, nil
}

// ginLoggerMiddleware 将 kydenul/log 作为 Gin 中间件
func ginLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 记录日志
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()

		if raw != "" {
			path = path + "?" + raw
		}

		Logger.Infof("[GIN] %3d | %13v | %15s | %-7s %s",
			statusCode,
			latency,
			clientIP,
			method,
			path,
		)

		if len(c.Errors) > 0 {
			Logger.Errorf("Request errors: %v", c.Errors.String())
		}

		if bodySize >= 0 {
			Logger.Debugf("Response body size: %d bytes", bodySize)
		}
	}
}
