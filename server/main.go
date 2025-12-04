package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	// Listen on TCP port
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer listener.Close()

	fmt.Println("TCP Server listening on localhost:8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}

		// Get client address
		fmt.Println("Client connected:", conn.RemoteAddr())
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		msg := scanner.Text()
		fmt.Printf("[%s] %s\n", conn.RemoteAddr(), msg)

		// Echo back with timestamp
		response := fmt.Sprintf("Echo: %s\n", msg)
		conn.Write([]byte(response))
	}

	fmt.Println("Client disconnected:", conn.RemoteAddr())
}
