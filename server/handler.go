package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"net-cat/models"
	"net-cat/utils"
)

// HandleClient manages an individual client connection
func HandleClient(conn net.Conn, server *models.ChatServer) {
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	// Send welcome message with ASCII art
	writer.WriteString(utils.WelcomeMessage)
	writer.Flush()

	// Read client name
	name, err := reader.ReadString('\n')
	if err != nil {
		conn.Close()
		return
	}

	// Clean and validate name
	name = strings.TrimRight(name, "\r\n")
	name = strings.TrimSpace(name)
	if name == "" {
		writer.WriteString("Name cannot be empty. Disconnecting.\r\n")
		writer.Flush()
		conn.Close()
		return
	}

	// Create client object
	client := models.NewClient(conn, name)

	// Register client with the server (this will send history and show prompt)
	server.Register <- client

	// Read messages from client in a loop
	for {
		message, err := client.Reader.ReadString('\n')
		if err != nil {
			// Client disconnected
			server.Unregister <- client
			return
		}

		// Clean the message (remove \r\n or \n)
		message = strings.TrimRight(message, "\r\n")
		message = strings.TrimSpace(message)

		// Skip empty messages (don't broadcast them)
		if message == "" {
			continue
		}

		// Format message with timestamp and username
		formattedMsg := FormatMessage(name, message)

		// Log on server side (without colors for server console)
		fmt.Printf("[%s] %s: %s\n", time.Now().Format("15:04:05"), name, message)

		// Broadcast to all clients
		// In HandleClient, change the broadcast line to:
		server.Broadcast <- models.BroadcastMessage{
			Message: formattedMsg,
			Sender:  client,
		}
	}
}

// FormatMessage creates a properly formatted chat message with colors
func FormatMessage(username, message string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	// Gray timestamp, Cyan username, White message
	return utils.ColorGray + "[" + timestamp + "]" + utils.ColorReset +
		utils.ColorCyan + "[" + username + "]" + utils.ColorReset +
		": " + message + "\r\n"
}

// GetPrompt generates the input prompt for a user with colors
func GetPrompt(username string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	// Gray timestamp, Green username
	return utils.ColorGray + "[" + timestamp + "]" + utils.ColorReset +
		utils.ColorGreen + "[" + username + "]" + utils.ColorReset + ": "
}
