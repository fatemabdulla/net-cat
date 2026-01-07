package models

import (
	"fmt"
	"sync"
	"time"
)


type ChatServer struct {
	Clients    map[*Client]bool // to store active clients
	Messages   []string         // store msg history
	Broadcast  chan string    
	Register   chan *Client   
	Unregister chan *Client     
	Mutex      sync.Mutex       // Mutex for protecting shared state (exported)
}

// function to create a new chatServer object
func NewChatServer() *ChatServer {
	return &ChatServer{
		Clients:    make(map[*Client]bool),
		Messages:   make([]string, 0),
		Broadcast:  make(chan string, 10),  // Buffered channel
		Register:   make(chan *Client, 10), // Buffered channel
		Unregister: make(chan *Client, 10), // Buffered channel
	}
}

// Run is the main event loop for the chat server
// It processes all channel operations in a single goroutine to avoid race conditions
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
		client.Send("Server is full. Maximum 10 connections allowed.\n")
		client.Close()
		return
	}

	// Add client to the map
	s.Clients[client] = true

	// Send message history to new client
	for _, msg := range s.Messages {
		client.Send(msg)
	}

	// Notify other clients about the new arrival
	joinMsg := client.Name + " has joined our chat...\n"
	s.NotifyOthers(joinMsg, client)
}

// HandleUnregister processes client disconnections
func (s *ChatServer) HandleUnregister(client *Client) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// check if client alr there
	if _, exists := s.Clients[client]; exists {
		delete(s.Clients, client)
		client.Close()

		// leaving msg
		leaveMsg := client.Name + " has left our chat...\n"
		s.NotifyOthers(leaveMsg, client)
	}
}

// HandleBroadcast distributes messages to all clients
func (s *ChatServer) HandleBroadcast(message string) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// add msg to history
	s.Messages = append(s.Messages, message)

	// send msg
	for client := range s.Clients {
		client.Send(message)
	}
}

// NotifyOthers sends a notification to all clients except the specified one
func (s *ChatServer) NotifyOthers(message string, sender *Client) {
	for client := range s.Clients {
		if client != sender {
			client.Send(message)
			// Re-display prompt for the client
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			prompt := fmt.Sprintf("[%s][%s]:", timestamp, client.Name)
			client.Send(prompt)
		}
	}
}
