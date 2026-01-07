package models

import (
	"fmt"
	"sync"
	"time"
)

// ChatServer manages all chat operations and client connections
type ChatServer struct {
	Clients    map[*Client]bool // Map of active clients
	Messages   []string         // Message history for new clients
	Broadcast  chan string      // Channel for broadcasting messages
	Register   chan *Client     // Channel for registering new clients
	Unregister chan *Client     // Channel for unregistering clients
	Mutex      sync.Mutex       // Mutex for protecting shared state
}

// NewChatServer creates and initializes a new chat server
func NewChatServer() *ChatServer {
	return &ChatServer{
		Clients:    make(map[*Client]bool),
		Messages:   make([]string, 0),
		Broadcast:  make(chan string, 10),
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

		case message := <-s.Broadcast:
			s.HandleBroadcast(message)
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
	for _, msg := range s.Messages {
		client.Send(msg)
	}

	// Notify other clients about the new arrival
	joinMsg := client.Name + " has joined our chat...\r\n"
	s.NotifyOthers(joinMsg, client)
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
		leaveMsg := client.Name + " has left our chat...\r\n"
		s.NotifyOthers(leaveMsg, client)
	}
}

// HandleBroadcast distributes messages to all clients
func (s *ChatServer) HandleBroadcast(message string) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// Add message to history
	s.Messages = append(s.Messages, message)

	// Send to all connected clients
	for client := range s.Clients {
		client.Send(message)
	}
}

// NotifyOthers sends a notification to all clients except the specified one
func (s *ChatServer) NotifyOthers(message string, sender *Client) {
	for client := range s.Clients {
		if client != sender {
			// Clear current line and send notification
			client.Send("\r\n" + message)
			// Show prompt again
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			prompt := fmt.Sprintf("[%s][%s]:", timestamp, client.Name)
			client.Send(prompt)
		}
	}
}