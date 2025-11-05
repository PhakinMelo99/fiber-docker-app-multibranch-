package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Create Fiber instance with custom config
	app := fiber.New(fiber.Config{
		AppName:          "Fiber Docker App v1.0.0",
		ServerHeader:     "Fiber",
		ReadBufferSize:   16384,
		WriteBufferSize:  16384,
		BodyLimit:        4 * 1024 * 1024,
		DisableKeepalive: false,
	})

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())

	// Routes
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Hello World 🌈",
			"status":  "success",
			"app":     "Fiber Docker App",
			"version": "1.0.0",
		})
	})

	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Pong 🏓",
			"status":  "success",
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"uptime":  "running",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// เพิ่ม endpoint ใหม่สำหรับทดสอบ
	app.Get("/api/info", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"app":        "Fiber Docker App",
			"version":    "1.0.0",
			"framework":  "Fiber v2",
			"go_version": "1.24.2",
			"port":       os.Getenv("PORT"),
		})
	})

	app.Get("/api/products", func(c *fiber.Ctx) error {
		products := []fiber.Map{
			{
				"id":      1,
				"name":    "Laptop",
				"price":   25000.00,
				"inStock": true,
			},
			{
				"id":      2,
				"name":    "Mouse",
				"price":   500.00,
				"inStock": true,
			},
			{
				"id":      3,
				"name":    "Keyboard",
				"price":   1200.00,
				"inStock": false,
			},
			{
				"id":      4,
				"name":    "Monitor",
				"price":   8000.00,
				"inStock": true,
			},
		}
		return c.JSON(fiber.Map{
			"status":   "success",
			"products": products,
			"count":    len(products),
		})
	})

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	// Channel to listen for interrupt signals for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		log.Printf("🚀 Server is starting on port %s...", port)
		log.Printf("🌐 Visit: http://localhost:%s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Printf("❌ Error starting server: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-quit
	log.Println("\n🛑 Shutting down server...")

	// Graceful shutdown
	if err := app.Shutdown(); err != nil {
		log.Printf("❌ Error during shutdown: %v", err)
	}

	log.Println("✅ Server stopped gracefully")
}