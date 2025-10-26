package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/nats-io/nats.go"
)

type UploadRequest struct {
	VideoID string `json:"video_id"`
	Title   string `json:"title"`
}

type UploadResponse struct {
	UploadID string `json:"upload_id"`
	Status   string `json:"status"`
	Message  string `json:"message"`
}

type TranscodeJob struct {
	UploadID  string `json:"upload_id"`
	VideoID   string `json:"video_id"`
	Filename  string `json:"filename"`
	ObjectKey string `json:"object_key"`
}

var minioClient *minio.Client
var natsConn *nats.Conn
var bucketName = "videos"

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize MinIO
	initMinIO()

	// Initialize NATS
	initNATS()

	// Initialize Fiber
	app := fiber.New(fiber.Config{
		AppName:      "Upload Service",
		BodyLimit:    5 * 1024 * 1024 * 1024, // 5GB
		ReadTimeout:  time.Minute * 30,
		WriteTimeout: time.Minute * 30,
		IdleTimeout:  time.Minute * 30,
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
			"service": "upload-service",
		})
	})

	// API Routes
	api := app.Group("/api/v1")
	uploadGroup := api.Group("/upload")

	uploadGroup.Post("/", uploadVideo)
	uploadGroup.Get("/status/:id", getUploadStatus)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	log.Printf("Upload Service starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func initMinIO() {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	if endpoint == "" {
		endpoint = "localhost:9000"
	}

	accessKeyID := os.Getenv("MINIO_ACCESS_KEY")
	if accessKeyID == "" {
		accessKeyID = "minioadmin"
	}

	secretAccessKey := os.Getenv("MINIO_SECRET_KEY")
	if secretAccessKey == "" {
		secretAccessKey = "minioadmin"
	}

	useSSL := os.Getenv("MINIO_USE_SSL") == "true"

	var err error
	minioClient, err = minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})

	if err != nil {
		log.Fatal("Failed to initialize MinIO client:", err)
	}

	// Create bucket if not exists
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		log.Printf("Error checking bucket existence: %v", err)
	}

	if !exists {
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Fatalf("Failed to create bucket %s: %v", bucketName, err)
		}
		log.Printf("Created bucket: %s", bucketName)
	}

	log.Println("MinIO initialized successfully")
}

func initNATS() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	var err error
	natsConn, err = nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}

	log.Println("NATS connected successfully")
}

func uploadVideo(c *fiber.Ctx) error {
	// Get file from form
	file, err := c.FormFile("video")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "No video file provided",
		})
	}

	// Generate unique upload ID
	uploadID := uuid.New().String()

	// Get original filename and extension
	filename := file.Filename
	objectKey := fmt.Sprintf("%s/%s", uploadID, filename)

	// Open uploaded file
	src, err := file.Open()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to open uploaded file",
		})
	}
	defer src.Close()

	// Upload to MinIO
	ctx := context.Background()
	_, err = minioClient.PutObject(
		ctx,
		bucketName,
		objectKey,
		src,
		file.Size,
		minio.PutObjectOptions{
			ContentType: file.Header.Get("Content-Type"),
		},
	)
	if err != nil {
		log.Printf("Failed to upload to MinIO: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to upload file",
		})
	}

	log.Printf("File uploaded successfully: %s", objectKey)

	// Get metadata from form
	videoID := c.FormValue("video_id")
	if videoID == "" {
		videoID = uuid.New().String()
	}

	title := c.FormValue("title")
	if title == "" {
		title = filename
	}

	// Publish transcoding job to NATS
	job := TranscodeJob{
		UploadID:  uploadID,
		VideoID:   videoID,
		Filename:  filename,
		ObjectKey: objectKey,
	}

	jobJSON, err := json.Marshal(job)
	if err != nil {
		log.Printf("Failed to marshal job: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create transcoding job",
		})
	}

	err = natsConn.Publish("transcode.video", jobJSON)
	if err != nil {
		log.Printf("Failed to publish job to NATS: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to queue transcoding job",
		})
	}

	log.Printf("Transcoding job queued: %s", uploadID)

	return c.JSON(UploadResponse{
		UploadID: uploadID,
		Status:   "uploaded",
		Message:  "Video uploaded and queued for transcoding",
	})
}

func getUploadStatus(c *fiber.Ctx) error {
	uploadID := c.Params("id")

	// TODO: Query actual upload status from database or cache
	// For now, return a mock response
	return c.JSON(fiber.Map{
		"upload_id": uploadID,
		"status":    "processing",
		"progress":  50,
		"message":   "Video is being transcoded",
	})
}
