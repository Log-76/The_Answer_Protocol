package main

import (
	"flag"
	"log/slog"
	"net"
	"os"
	"the_answer_protocol/src/world"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	addr := flag.String("addr", ":8080", "TCP listen address")
	worldPath := flag.String("world", "data/world.yaml", "path to the world file")
	startRoom := flag.String("start", "destiny_islands", "id of the spawn room")
	flag.Parse()
	w, err := world.LoadWorld(*worldPath)
	if err != nil {
		slog.Error("reading world.yaml failed", "err", err)
		os.Exit(1)
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		slog.Error("listen failed", "err", err)
		os.Exit(1)
	}
	defer listener.Close()
	slog.Info("server started", "port", *addr)
	hub, err := NewHub(w.World.Locations, w.World.Npc, *startRoom, w.World.Items, w.World.Quest)
	if err != nil {
		slog.Error("Hub initialization failed", "err", err)
		os.Exit(1)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			slog.Warn("accept failed", "err", err)
			continue
		}
		go hub.serveConn(conn)
	}
}
