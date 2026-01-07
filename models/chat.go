package models

import (
	"fmt"
	"net-cat/utils"
	"sync"
	"time"
)

// ChatServer manages all chat operations and client connections
// In chat.go
// Add this struct before ChatServer
type BroadcastMessage struct {
	Message string
	Sender  *Client
}

// ChatServer manages all chat operations and client connections
type ChatServer struct {
	Clients    map[*Client]bool
	Messages   []string
	Broadcast  chan BroadcastMessage // Changed from chan string
	Register   chan *Client
	Unregister chan *Client
	Mutex      sync.Mutex
}

// HandleBroadcast distributes messages to all clients except the sender
// HandleBroadcast distributes messages to all clients except the sender
func (s *ChatServer) HandleBroadcast(bm BroadcastMessage) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// Add message to history
	s.Messages = append(s.Messages, bm.Message)

	// Send to all connected clients EXCEPT the sender
	for client := range s.Clients {
		if client != bm.Sender {
			// Clear current line and move to new line before showing message
			client.Send("\r\n" + bm.Message)
			
			// Show prompt again after message
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			prompt := utils.ColorGray + "[" + timestamp + "]" + utils.ColorReset +
				utils.ColorGreen + "[" + client.Name + "]" + utils.ColorReset + ": "
			client.Send(prompt)
		}
	}
}

// NewChatServer creates and initializes a new chat server
func NewChatServer() *ChatServer {
	return &ChatServer{
		Clients:    make(map[*Client]bool),
		Messages:   make([]string, 0),
		Broadcast:  make(chan BroadcastMessage, 10), // Changed type
		Register:   make(chan *Client, 10),
		Unregister: make(chan *Client, 10),
	}
}

// Run is the main event loop for the chat server
func (s *ChatServer) Run() {
	for {
		select {
		case client := <-s.Register:
			s.HandleRegister(client)

		case client := <-s.Unregister:
			s.HandleUnregister(client)

		case bm := <-s.Broadcast: // Changed from 'message' to 'bm'
			s.HandleBroadcast(bm)
		}
	}
}

// HandleRegister processes new client registrations
func (s *ChatServer) HandleRegister(client *Client) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// Check if server is full (max 10 clients)
	if len(s.Clients) >= 10 {
		client.Send("Server is full. Maximum 10 connections allowed.\r\n")
		client.Close()
		fmt.Printf("Connection rejected (server full): %s\n", client.Name)
		return
	}

	// Add client to the map
	s.Clients[client] = true
	fmt.Printf("%s has joined the chat\n", client.Name)

	// Send message history to new client
	if len(s.Messages) > 0 {
		for _, msg := range s.Messages {
			client.Send(msg)
		}
	}

	// Show prompt to the new client after history
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	prompt := utils.ColorGray + "[" + timestamp + "]" + utils.ColorReset +
		utils.ColorGreen + "[" + client.Name + "]" + utils.ColorReset + ": "
	client.Send(prompt)

	// Notify other clients about the new arrival
	if len(s.Clients) > 1 { // Only notify if there are other clients
		joinMsg := utils.ColorYellow + client.Name + " has joined our chat..." + utils.ColorReset + "\r\n"
		s.NotifyOthers(joinMsg, client)
	}
}

// HandleUnregister processes client disconnections
func (s *ChatServer) HandleUnregister(client *Client) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// Check if client exists
	if _, exists := s.Clients[client]; exists {
		delete(s.Clients, client)
		client.Close()
		fmt.Printf("%s has left the chat\n", client.Name)

		// Notify other clients about the departure
		if len(s.Clients) > 0 { // Only notify if there are remaining clients
			leaveMsg := utils.ColorRed + client.Name + " has left our chat..." + utils.ColorReset + "\r\n"
			s.NotifyOthers(leaveMsg, client)
		}
	}
}

// func (s *ChatServer) HandleBroadcast(message string) {
// 	s.Mutex.Lock()
// 	defer s.Mutex.Unlock()

// 	// Add message to history
// 	s.Messages = append(s.Messages, message)

// 	// Send to all connected clients
// 	for client := range s.Clients {
// 		client.Send(message)
// 		// Show prompt again after message
// 		timestamp := time.Now().Format("2006-01-02 15:04:05")
// 		prompt := utils.ColorGray + "[" + timestamp + "]" + utils.ColorReset +
// 			utils.ColorGreen + "[" + client.Name + "]" + utils.ColorReset + ": "
// 		client.Send(prompt)
// 	}
// }

// NotifyOthers sends a notification to all clients except the specified one
func (s *ChatServer) NotifyOthers(message string, sender *Client) {
	for client := range s.Clients {
		if client != sender {
			// Clear current line and move to new line before notification
			client.Send("\r\n" + message)
			
			// Show prompt again
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			prompt := utils.ColorGray + "[" + timestamp + "]" + utils.ColorReset +
				utils.ColorGreen + "[" + client.Name + "]" + utils.ColorReset + ": "
			client.Send(prompt)
		}
	}
}
