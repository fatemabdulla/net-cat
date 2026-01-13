package server

import (
	"log"
	"net"

	"net-cat/models"
)

func Start(port string) error {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	defer listener.Close()

	chatServer := models.NewChatServer()
	go chatServer.Run()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		//max connections

		go func(conn net.Conn) {
			chatServer.Mutex.Lock()
			if len(chatServer.Clients)+chatServer.PendingCount >= 10 {
				chatServer.Mutex.Unlock()
				conn.Write([]byte("Server is full. Maximum 10 connections allowed.\r\n"))
				conn.Close()
				return
			}
			chatServer.PendingCount++
			chatServer.Mutex.Unlock()

			HandleClient(conn, chatServer)
		}(conn)
	}
}
