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
	name = strings.TrimSpace(name)
	if name == "" {
		writer.WriteString("Name cannot be empty. Disconnecting.\r\n")
		writer.Flush()
		conn.Close()
		return
	}

	// Create client object
	client := models.NewClient(conn, name)

	// Register client with the server
	server.Register <- client

	// Display initial prompt
	prompt := getPrompt(name)
	client.Send(prompt)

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
			client.Send(getPrompt(name))
			continue
		}

		// Format message with timestamp and username
		formattedMsg := formatMessage(name, message)

		// Log on server side
		fmt.Print(formattedMsg)

		// Broadcast to all clients (this already includes the sender)
		server.Broadcast <- formattedMsg

		// Show prompt again for this client
		client.Send(getPrompt(name))
	}
}

// formatMessage creates a properly formatted chat message
func formatMessage(username, message string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s][%s]:%s\r\n", timestamp, username, message)
}

// getPrompt generates the input prompt for a user
func getPrompt(username string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s][%s]:", timestamp, username)
}