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

func HandleClient(conn net.Conn, server *models.ChatServer) {
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	writer.WriteString(utils.WelcomeMessage)
	writer.Flush()

	// get chatter name
	name, err := reader.ReadString('\n')
	if err != nil {
		conn.Close()
		return
	}

	// handle the name from: space- 
	name = strings.TrimRight(name, "\r\n")
	name = strings.TrimSpace(name)
	if name == "" {
		writer.WriteString("Name cannot be empty. Disconnecting.\r\n")
		writer.Flush()
		conn.Close()
		return
	}
	client := models.NewClient(conn, name)

	// this will send history and show prompt to the new chatter
	server.Register <- client
	for {
		message, err := client.Reader.ReadString('\n')
		if err != nil {
			server.Unregister <- client
			return
		}

		// handle msg
		message = strings.TrimRight(message, "\r\n")
		message = strings.TrimSpace(message)
		if message == "" { // if msg is empty
			client.Send("\r\033[K") // Clear line
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			prompt := "[" + timestamp + "]" + utils.ColorReset +
				utils.ColorGreen + "[" + name + "]" + utils.ColorReset + ": "
			client.Send(prompt)
			continue
		}

		formattedMsg := FormatMessage(name, message)
		fmt.Printf("[%s] %s: %s\n", time.Now().Format("15:04:05"), name, message)

		server.Broadcast <- models.BroadcastMessage{
			Message: formattedMsg,
			Sender:  client,
		}
		
		// for the prompt -- to make it more realistic
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		prompt := "[" + timestamp + "]" + utils.ColorReset +
			utils.ColorGreen + "[" + name + "]" + utils.ColorReset + ": "
		client.Send(prompt)
	}
}

func FormatMessage(username, message string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	
	return "[" + timestamp + "]" + utils.ColorReset +
		utils.ColorCyan + "[" + username + "]" + utils.ColorReset +
		": " + message + "\r\n"
}