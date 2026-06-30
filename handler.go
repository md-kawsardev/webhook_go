package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Webhook data structure
type WebhookPayload struct {
	Event   string                 `json:"event"`
	Sender  string                 `json:"sender"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details"`
}

// Production security: signature verification function
func verifySignature(bodyBytes []byte, gotSignature string, secret string) bool {
	if secret == "" {
		return false
	}
	// Calculating HMAC-SHA256
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(bodyBytes)
	expectedSignature := "sha256=" + hex.EncodeToString(h.Sum(nil))

	// Secure Comparison (to prevent timing attacks)
	return hmac.Equal([]byte(gotSignature), []byte(expectedSignature))
}

// main handler
func HandleWebhook(c *gin.Context) {
	// Reading the body of the request (requires body bytes for signature checking)
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot read request body"})
		return
	}

	// After reading the body it is empty, so the body is re-stored for the gene
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Extracting signatures from headers
	signature := c.GetHeader("X-Hub-Signature-256")
	webhookSecret := Secret

	if !verifySignature(bodyBytes, signature, webhookSecret) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid webhook signature. Unauthorized!"})
		return
	}

	// Parsing JSON
	var payload WebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	// Running the go-routine in the background so that the client gets a response in 1 millisecond
	go processWebhookInBackground(payload)

	// Providing quick response to the client
	c.JSON(http.StatusOK, gin.H{"status": "verified & accepted"})
}

// Sending data to Discord in the background
func processWebhookInBackground(payload WebhookPayload) {
	log.Printf("[BACKGROUND] Processing event: %s from %s", payload.Event, payload.Sender)

	if DiscordWebhookURL == "" {
		log.Println("[WARN] Discord Webhook URL is empty. Skipping notification.")
		return
	}

	// Creating messages in Discord's format
	discordMessage := map[string]string{
		"content": "New Webhook Event Alert!\n" +
			"Event: " + payload.Event + "\n" +
			"User: " + payload.Sender + "\n" +
			"Message: " + payload.Message,
	}

	jsonBytes, _ := json.Marshal(discordMessage)

	// Sending POST requests to the Discord API
	resp, err := http.Post(DiscordWebhookURL, "application/json", bytes.NewBuffer(jsonBytes))
	if err != nil {
		log.Printf("[ERROR] Failed to send to Discord: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK {
		log.Println("[SUCCESS] Notification sent to Discord successfully!")
	} else {
		log.Printf("[WARN] Discord returned status code: %d", resp.StatusCode)
	}
}
