package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Global variables can be used directly from any file
var Port string
var DiscordWebhookURL string
var Secret string

func LoadConfig() {
	// Loading the .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Info: No .env file found, using system environment variables")
	}

	// Assigning data to variables
	Port = os.Getenv("PORT")
	if Port == "" {
		Port = "8080"
	}

	Secret = os.Getenv("SECRET")
	if Secret == "" {
		log.Println("Secret key not found")
	}

	DiscordWebhookURL = os.Getenv("DISCORD_WEBHOOK_URL")
}
