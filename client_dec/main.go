// broken/client_dec/main.go
package main

import (
	"fmt"
	"net"
)

func main() {
	fmt.Println("Remove client running... removing 10 repeatedly (new connection per iteration)")
	for i := 0; i < 50; i++ { // 50 iterations
		conn, err := net.Dial("tcp", "localhost:8000")
		if err != nil {
			fmt.Println("Error connecting:", err)
			continue
		}
		_, err = conn.Write([]byte("REMOVE 10\n"))
		if err != nil {
			fmt.Println("Error sending:", err)
		}
		conn.Close()
		// No sleep - maximum concurrency to trigger race conditions!
	}
	fmt.Println("Remove client finished")
}
