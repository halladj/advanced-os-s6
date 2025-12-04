// broken/client_inc/main.go
package main

import (
	"fmt"
	"net"
)

func main() {
	fmt.Println("Add client running... adding 10 repeatedly (new connection per iteration)")
	for i := 0; i < 50; i++ { // 50 iterations
		conn, err := net.Dial("tcp", "localhost:8000")
		if err != nil {
			fmt.Println("Error connecting:", err)
			continue
		}
		_, err = conn.Write([]byte("ADD 10\n"))
		if err != nil {
			fmt.Println("Error sending:", err)
		}
		conn.Close()
		// No sleep - maximum concurrency to trigger race conditions!
	}
	fmt.Println("Add client finished")
}
