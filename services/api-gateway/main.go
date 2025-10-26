package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName: "Video Streaming API Gateway",
	})

	// Middleware
	app.Use(helmet.New())
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Content-Type,Authorization",
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "api-gateway",
		})
	})

	// API Documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	// API Routes
	api := app.Group("/api/v1")

	// Auth routes
	authGroup := api.Group("/auth")
	authGroup.Post("/register", authHandler("register"))
	authGroup.Post("/login", authHandler("login"))
	authGroup.Post("/logout", authHandler("logout"))

	// Video routes
	videoGroup := api.Group("/videos")
	videoGroup.Get("/", videoHandler("list"))
	videoGroup.Get("/:id", videoHandler("get"))
	videoGroup.Post("/", videoHandler("create"))
	videoGroup.Put("/:id", videoHandler("update"))
	videoGroup.Delete("/:id", videoHandler("delete"))

	// Upload routes
	uploadGroup := api.Group("/upload")
	uploadGroup.Post("/", uploadHandler("upload"))
	uploadGroup.Post("/chunk", uploadHandler("chunk"))
	uploadGroup.Get("/status/:id", uploadHandler("status"))

	// User routes
	userGroup := api.Group("/users")
	userGroup.Get("/:id", userHandler("get"))
	userGroup.Get("/:id/history", userHandler("history"))
	userGroup.Get("/:id/favorites", userHandler("favorites"))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API Gateway starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func authHandler(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authServiceURL := os.Getenv("AUTH_SERVICE_URL")
		if authServiceURL == "" {
			authServiceURL = "http://localhost:8081"
		}

		// Forward request to auth service
		// TODO: Implement proxy
		return c.JSON(fiber.Map{
			"message": "Auth service - " + action,
			"status":  "not_implemented",
		})
	}
}

func videoHandler(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		videoServiceURL := os.Getenv("VIDEO_SERVICE_URL")
		if videoServiceURL == "" {
			videoServiceURL = "http://localhost:8082"
		}

		// Forward request to video service
		// TODO: Implement proxy
		return c.JSON(fiber.Map{
			"message": "Video service - " + action,
			"status":  "not_implemented",
		})
	}
}

func uploadHandler(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		uploadServiceURL := os.Getenv("UPLOAD_SERVICE_URL")
		if uploadServiceURL == "" {
			uploadServiceURL = "http://localhost:8083"
		}

		// Forward request to upload service
		// TODO: Implement proxy
		return c.JSON(fiber.Map{
			"message": "Upload service - " + action,
			"status":  "not_implemented",
		})
	}
}

func userHandler(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userServiceURL := os.Getenv("USER_SERVICE_URL")
		if userServiceURL == "" {
			userServiceURL = "http://localhost:8084"
		}

		// Forward request to user service
		// TODO: Implement proxy
		return c.JSON(fiber.Map{
			"message": "User service - " + action,
			"status":  "not_implemented",
		})
	}
}
