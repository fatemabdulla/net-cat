package utils

import (
	"fmt"
	"os"
)

const DefaultPort = "8989"

func GetPort() string {
	args := os.Args[1:]

	if len(args) == 0 {
		return DefaultPort
	}

	if len(args) == 1 {
		return args[0]
	}

	fmt.Println("[USAGE]: ./TCPChat $port")
	os.Exit(1)
	return ""
}
