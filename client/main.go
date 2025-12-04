package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	socketPath := "/tmp/echo.sock"

	// Connect to Unix socket
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to server")

	// Send messages
	messages := []string{"Hello", "World", "from UDS"}
	reader := bufio.NewReader(conn)

	for _, msg := range messages {
		// Send message
		fmt.Fprintf(conn, "%s\n", msg)

		// Read response
		response, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Read error:", err)
			break
		}
		fmt.Print("Server says: ", response)
	}
}
