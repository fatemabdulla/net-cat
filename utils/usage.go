package utils

import "os"

const DefaultPort = "8989"

func ParsePort() string {
	args := os.Args[1:]

	if len(args) == 0 {
		return DefaultPort
	}

	if len(args) == 1 {
		return args[0]
	}

	println("[USAGE]: ./TCPChat $port")
	os.Exit(1)
	return ""
}
