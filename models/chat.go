package models

import (
	"fmt"
	"net-cat/utils"
	"sync"
	"time"
)

type BroadcastMessage struct {
	Message string
	Sender  *Client
}

type ChatServer struct {
	Clients      map[*Client]bool
	PendingCount int
	Messages     []string
	Broadcast    chan BroadcastMessage
	Register     chan *Client
	Unregister   chan *Client
	Mutex        sync.Mutex
}



func (s *ChatServer) HandleBroadcast(bm BroadcastMessage) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// add msg to history
	s.Messages = append(s.Messages, bm.Message)

	// CRITICAL FIX: Only clear line and send message to recipients
	// DO NOT send new prompts here - users type at their own pace
	for client := range s.Clients {
		if client != bm.Sender { // dont send the bm to the sender himself!
			// Clear the current line (where they might be typing)
			client.Send("\r\033[K")
			// Send the broadcast message
			client.Send(bm.Message)
			// Redisplay their prompt so they can continue typing
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			prompt := "[" + timestamp + "]" + utils.ColorReset +
				utils.ColorGreen + "[" + client.Name + "]" + utils.ColorReset + ": "
			client.Send(prompt)
		}
	}
}

// start a new chat server
func NewChatServer() *ChatServer {
	return &ChatServer{
		Clients:    make(map[*Client]bool),
		Messages:   make([]string, 0),
		Broadcast:  make(chan BroadcastMessage, 10),
		Register:   make(chan *Client, 10),
		Unregister: make(chan *Client, 10),
	}
}

// run server and handle any even that occur
func (s *ChatServer) Run() {
	for {
		select {
		case client := <-s.Register:
			s.HandleRegister(client)

		case client := <-s.Unregister:
			s.HandleUnregister(client)

		case bm := <-s.Broadcast: 
			s.HandleBroadcast(bm)
		}
	}
}


func (s *ChatServer) HandleRegister(client *Client) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	if len(s.Clients) >= 10 {
		client.Send("Server is full. Maximum 10 connections allowed.\r\n")
		client.Close()
		fmt.Printf("Connection rejected (server full): %s\n", client.Name)
		return
	}

	// add chatter to the map w the rest
	s.Clients[client] = true
	fmt.Printf("%s has joined the chat\n", client.Name)

	// print msgs history
	if len(s.Messages) > 0 {
		for _, msg := range s.Messages {
			client.Send(msg)
		}
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	prompt :=  "[" + timestamp + "]" + utils.ColorReset +
		utils.ColorGreen + "[" + client.Name + "]" + utils.ColorReset + ": "
	client.Send(prompt)

	// print to other chatters that the new user joined
	if len(s.Clients) > 1 {
		joinMsg := utils.ColorYellow + client.Name + " has joined our chat..." + utils.ColorReset + "\r\n"
		s.NotifyOthers(joinMsg, client)
	}
}
// when user exits the terminal
func (s *ChatServer) HandleUnregister(client *Client) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// check if client extist 
	if _, exists := s.Clients[client]; exists {
		delete(s.Clients, client)
		client.Close()
		fmt.Printf("%s has left the chat\n", client.Name)

		
		if len(s.Clients) > 0 { 
			leaveMsg := utils.ColorRed + client.Name + " has left our chat..." + utils.ColorReset + "\r\n"
			s.NotifyOthers(leaveMsg, client)
		}
	}
}

// send to all users except the sender of the msg in the params
func (s *ChatServer) NotifyOthers(message string, sender *Client) {
	for client := range s.Clients {
		if client != sender {
			client.Send("\r\n" + message)
			
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			prompt :=  "[" + timestamp + "]" + utils.ColorReset +
				utils.ColorGreen + "[" + client.Name + "]" + utils.ColorReset + ": "
			client.Send(prompt)
		}
	}
}
