package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type HttpServer struct {
	app *fiber.App
}

func NewHttpServer() *HttpServer {
	app := fiber.New(fiber.Config{
		BodyLimit:         1024 * 1024,
		AppName:           "VaultService",
		StreamRequestBody: true,
	})

	var methods = []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodPut, fiber.MethodDelete}
	var headers = []string{
		fiber.HeaderAccept,
		fiber.HeaderContentType,
		fiber.HeaderAuthorization,
		fiber.HeaderContentLength,
		fiber.HeaderAcceptEncoding,
	}

	corsConfig := cors.New(cors.Config{
		AllowOrigins:     strings.Join([]string{"http://localhost:8080"}, ", "),
		AllowMethods:     strings.Join(methods, ", "),
		AllowHeaders:     strings.Join(headers, ", "),
		AllowCredentials: true,
		MaxAge:           300,
	})

	app.Use(corsConfig)

	app.Use(logger.New(logger.Config{
		Format:       "${time} | ${status} | ${latency} | ${ip} | ${method} | ${path} | ${error}\n",
		TimeFormat:   "15:04:05",
		TimeZone:     "Europe/Moscow",
		TimeInterval: 500 * time.Millisecond,
	}))

	return &HttpServer{
		app: app,
	}
}

func (s *HttpServer) App() *fiber.App {
	return s.app
}

func (s *HttpServer) Start(host, port string) {
	log.Error(s.app.Listen(fmt.Sprintf("%s:%s", host, port)))
}
