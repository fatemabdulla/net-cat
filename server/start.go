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

	//accept chatters/ ppl
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		go HandleClient(conn, chatServer)// Handle each client in a separate goroutine
	}
}