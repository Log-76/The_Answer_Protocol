package main

import (
	"log/slog"
	"net"
	"os"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		slog.Error("listen failed", "err", err)
		os.Exit(1)
	}
	defer listener.Close()
	slog.Info("server started", "port", 8080)

	hub := NewHub(nil)
	for {
		conn, err := listener.Accept()
		if err != nil {
			slog.Warn("accept failed", "err", err)
			continue
		}
		go hub.serveConn(conn)
	}
}
