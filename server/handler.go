package server

import (
	"bufio"
	"fmt"
	"net"
	"net-cat/models"
	"net-cat/utils"
	"strings"
	"time"
)


func HandleClient(conn net.Conn, server *models.ChatServer) {
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)


	writer.WriteString(utils.WelcomeMessage)
	writer.Flush()

	
	name, err := reader.ReadString('\n')
	if err != nil {
		conn.Close()
		return
	}

	name = strings.TrimSpace(name)
	if name == "" {
		writer.WriteString("Name cannot be empty. Disconnecting.\n")
		writer.Flush()
		conn.Close()
		return
	}


	client := models.NewClient(conn, name)


	server.Register <- client

	client.Send(getPrompt(name))

	for {
		message, err := client.Reader.ReadString('\n')
		if err != nil {
			server.Unregister <- client
			return
		}

		message = strings.TrimSpace(message)

		if message == "" { // skipp empty msgs
			client.Send(getPrompt(name))
			continue
		}
		formattedMsg := formatMessage(name, message)

		server.Broadcast <- formattedMsg

		client.Send(getPrompt(name))
	}
}

// [YYYY-MM-DD HH:MM:SS][username]:message
func formatMessage(username, message string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s][%s]:%s\n", timestamp, username, message)
}

// [YYYY-MM-DD HH:MM:SS][username]:
func getPrompt(username string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s][%s]:", timestamp, username)
}