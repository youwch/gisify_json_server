package utils

import (
	"os"
	"time"
	"runtime"
	"fmt"
	"encoding/json"
	
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/etag"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func NewHTTPServer() *fiber.App {
	s := fiber.New(fiber.Config{
		// TODO 名称配置
		AppName:                   "gisify_json_server",
		BodyLimit:                 4 * 1024 * 1024,
		CaseSensitive:             true,
		// ColorScheme
		CompressedFileSuffix:      ".gisify.gz",
		Concurrency:               256 * 1024,
		DisableDefaultContentType: false,
		DisableDefaultDate:        false,
		DisableHeaderNormalizing:  false,
		DisableKeepalive:          false,
		DisableStartupMessage:     true,
		ETag:                      false,
		ErrorHandler:              fiber.DefaultErrorHandler,
		GETOnly:                   false,
		Immutable:                 false,
		JSONDecoder:               json.Unmarshal,
		JSONEncoder:               json.Marshal,
		Prefork:                   false,
		ReadBufferSize:            4096,
		ServerHeader:              "gisify",
		StrictRouting:             false,
		UnescapePath:              false,
	})

	// 跨域
	s.Use(cors.New(cors.Config{
		Next:             nil,
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH",
		AllowHeaders:     "",
		AllowCredentials: false,
		ExposeHeaders:    "",
		MaxAge:           0,
	}))

	// Etag
	s.Use(etag.New())
	// compress
	s.Use(compress.New(compress.Config{
		Level: 1,
	}))

	// compress
	s.Use(compress.New(compress.Config{
		Level: 1,
	}))
	
	// recover
	s.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c *fiber.Ctx ,e interface{}) {
			buf := make([]byte, 1024)
			buf = buf[:runtime.Stack(buf, false)]
			_, _ = fmt.Fprintf(os.Stderr, "panic: \n%s\n%v\n%s\n", time.Now().UTC().Local(), e, buf)
		},
	}))

	return  s
}