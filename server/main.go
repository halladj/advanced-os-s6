package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Remove existing socket file
	socketPath := "/tmp/echo.sock"
	os.Remove(socketPath)

	// Create Unix socket listener
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server listening on", socketPath)

	for {
		//blocking function
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		fmt.Println("Received:", msg)
		conn.Write([]byte("Echo: " + msg + "\n"))
	}
}
