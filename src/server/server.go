package main

import ("net",
	"log",
	"strings",
	"time")

var startTime time.Time

func main() {
	startTime = time.now()
	listener, error = net.Listener("tcp", 8080)
	if error != nil{
		return fmt.Errorf("Failed to establish the servers: %w", error)
	}
	defer listener.Close()
	fmt.Println("TCP server started on port: 8080")
	for {
		conn, error = listener.accept()
		if error != nil {
			return fmt.Errorf("Failed to read command: %w", error)
			continue
		}
		go tcp_handle_connection(conn)
	}
}

func tcp_handle_connection(conn net.Conn) {
	defer conn.Close()
