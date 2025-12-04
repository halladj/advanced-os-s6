// broken/server/main.go
package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type Warehouse struct {
	Stock int
}

// Shared warehouse - accessed by multiple goroutines!
var store = Warehouse{Stock: 1000}

// Processes commands directly - no locks, no queues
func processCommand(cmd string) {
	var amount int
	cmd = strings.TrimSpace(cmd)
	if strings.HasPrefix(cmd, "ADD") {
		fmt.Sscanf(cmd, "ADD %d", &amount)
		store.Stock += amount // RACE CONDITION HERE!
		fmt.Printf("Processed ADD %d → Current stock: %d\n", amount, store.Stock)
	} else if strings.HasPrefix(cmd, "REMOVE") {
		fmt.Sscanf(cmd, "REMOVE %d", &amount)
		if store.Stock >= amount {
			store.Stock -= amount // RACE CONDITION HERE!
			fmt.Printf("Processed REMOVE %d → Current stock: %d\n", amount, store.Stock)
		} else {
			fmt.Printf("REMOVE %d failed → Stock unchanged: %d\n", amount, store.Stock)
		}
	} else if cmd == "BALANCE" {
		fmt.Println("Current stock:", store.Stock)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	// Process ONE message per connection to enable true concurrency
	msg, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	processCommand(msg)
}

func main() {
	listener, err := net.Listen("tcp", ":8000")
	if err != nil {
		panic(err)
	}
	fmt.Println("Warehouse server running on port 8000 (BROKEN - NO SYNC)")
	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleClient(conn) // Each client runs concurrently!
	}
}
