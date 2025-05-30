package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file for local development
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Fetch environment variables
	appEnv := os.Getenv("APP_ENV")
	log.Printf("Running in %s environment", appEnv)	
}
