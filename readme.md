## net-cat
Net-Cat is a recreation of NetCat-style TCP chat built with Go. 

## Features
- A TCP server supporting multiple client connections
- A username prompt on connection
- Message timestamps
- Chat history for newly connected clients
- Server capacity limit
- ANSI color formatting
- Join and leave notifications

## Requirements
- Go 1.20 or newer
- Terminal access
- For windows clients: Telnet
- For linux/macOS clients: nc or telnet

## Running the server & connecting
```bash
./TCPChat.exe
```

Expected output:
```bash
Listening on the port :8989
Waiting for connections...
```

To connect for windows clients:
```bash
telnet localhost 8989
```

To connect for linux/macOS clients:
```bash
nc localhost 8989
```

## Project demo
Connection to the chat and messages sent
![demo](demo/TCPChat.png)
