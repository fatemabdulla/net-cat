package main

import (
	"fmt"
	"log"
	"net-cat/server"
	"net-cat/utils"
)

func main() {
	// get the port #
	port := utils.GetPort()
	fmt.Println("Listening on the port :" + port) // confirm port #

	fmt.Println("Waiting for connections...")
	
	if err := server.Start(port); err != nil {
		log.Fatal("Server error:", err)
	}
}
