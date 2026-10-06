package main

import (
	"log/slog"
	"net"
	"the_answer_protocol/src/world"
	"os"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	world, err := world.LoadWorld("world.yaml")
	room := world.World.Locations["destiny_islands"]
	println(room.Name)
	if err != nil {
		slog.Error("reading world.yaml failed", "err", err)
		os.Exit(1)
	}
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		slog.Error("listen failed", "err", err)
		os.Exit(1)
	}
	defer listener.Close()
	slog.Info("server started", "port", 8080)
	hub := NewHub(world.World.Locations)
	for {
		conn, err := listener.Accept()
		if err != nil {
			slog.Warn("accept failed", "err", err)
			continue
		}
		go hub.serveConn(conn, room)
	}
}
