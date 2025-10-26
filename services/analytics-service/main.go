package main

import (
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type VideoAnalytics struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VideoID   uint      `json:"video_id" gorm:"index"`
	UserID    uint      `json:"user_id" gorm:"index"`
	EventType string    `json:"event_type"` // view, play, pause, complete
	WatchTime int       `json:"watch_time"` // in seconds
	CreatedAt time.Time `json:"created_at"`
}

type VideoStats struct {
	VideoID        uint `json:"video_id"`
	ViewCount      int  `json:"view_count"`
	TotalWatchTime int  `json:"total_watch_time"`
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	var err error
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "./analytics.db"
	}

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&VideoAnalytics{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize Fiber
	app := fiber.New(fiber.Config{
		AppName: "Analytics Service",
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
			"service": "analytics-service",
		})
	})

	// API Routes
	api := app.Group("/api/v1")

	// Track event
	api.Post("/track", trackEvent(db))

	// Get video stats
	api.Get("/stats/video/:id", getVideoStats(db))

	// Get popular videos
	api.Get("/popular", getPopularVideos(db))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	log.Printf("Analytics Service starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func trackEvent(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var analytics VideoAnalytics
		if err := c.BodyParser(&analytics); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid request",
			})
		}

		analytics.CreatedAt = time.Now()

		if err := db.Create(&analytics).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Failed to track event",
			})
		}

		return c.JSON(analytics)
	}
}

func getVideoStats(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		videoID := c.Params("id")

		var viewCount int64
		var totalWatchTime int64

		// Count views
		db.Model(&VideoAnalytics{}).Where("video_id = ? AND event_type = ?", videoID, "view").Count(&viewCount)

		// Sum watch time
		db.Model(&VideoAnalytics{}).Where("video_id = ?", videoID).Select("COALESCE(SUM(watch_time), 0)").Scan(&totalWatchTime)

		stats := VideoStats{
			VideoID:        uint(viewCount),
			ViewCount:      int(viewCount),
			TotalWatchTime: int(totalWatchTime),
		}

		return c.JSON(stats)
	}
}

func getPopularVideos(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		type PopularVideo struct {
			VideoID   uint `json:"video_id"`
			ViewCount int  `json:"view_count"`
		}

		var popular []PopularVideo

		db.Model(&VideoAnalytics{}).
			Select("video_id, COUNT(*) as view_count").
			Where("event_type = ?", "view").
			Group("video_id").
			Order("view_count DESC").
			Limit(10).
			Scan(&popular)

		return c.JSON(popular)
	}
}
