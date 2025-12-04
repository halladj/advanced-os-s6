package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

func main() {
	// Connect to TCP server
	conn, err := net.Dial("tcp", ":8080")
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to TCP server")

	// Send messages
	messages := []string{
		"Hello from TCP client",
		"Final message",
	}

	reader := bufio.NewReader(conn)

	for i, msg := range messages {
		// Send message
		fmt.Printf("Sending message %d: %s\n", i+1, msg)
		fmt.Fprintf(conn, "%s\n", msg)

		// Read response
		response, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Read error:", err)
			break
		}
		fmt.Print("Server response: ", response)

		time.Sleep(time.Second)
	}
}
