package main

import (
	"agent-fullstack-backend/core/config"
	"agent-fullstack-backend/core/seed"
	"agent-fullstack-backend/router"
	"log"
	"os"
)

func main() {
	// 1. Initialize database and seed it
	config.InitConfig()
	seed.SeedDatabase()

	// 2. Setup the router
	r := router.SetupRouter()

	// 3. Start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}
	log.Printf("Starting server on :%s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
