package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "server address (host:port)")
	flag.Parse()
	conn, err := net.Dial("tcp", *addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot connect to server:", err)
		os.Exit(1)
	}
	defer conn.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(conn)
		sc.Buffer(make([]byte, 0, 4096), 1<<20)
		for sc.Scan() {
			fmt.Println(sc.Text())
		}
	}()
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			if _, err := fmt.Fprintf(conn, "%s\n", sc.Text()); err != nil {
				return
			}
		}
		fmt.Fprintln(conn, "QUIT")
		time.AfterFunc(2*time.Second, func() { conn.Close() })
	}()
	<-done
	fmt.Println("Connection closed.")
}
