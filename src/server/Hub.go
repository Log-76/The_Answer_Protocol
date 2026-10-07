package main

import (
	"net"
	"sync"
	"time"
	"log/slog"
	"the_answer_protocol/src/world"

)

type Group struct{
	nbr	int
}

type Hub struct {
	startRoom	*Room
	rooms   map[string]world.Room
	npcs    map[string]world.NPC
	clients map[string]*Client
	groups  map[string]*Group
	mu      sync.Mutex
}

type Room struct {
	id          string
	name        string
	description string
	exits       map[string]string
	players     map[string]*Client
	items       []world.Item
	npcs        []world.NPC
}

func NewHub(rooms map[string]world.Room, npcs map[string]world.NPC) *Hub {
	h := &Hub{
		rooms:   make(map[string]world.Room),
		npcs:    make(map[string]world.NPC),
		clients: make(map[string]*Client),
		groups:  make(map[string]*Group),
	}
	for _, room := range rooms {
		h.rooms[room.Name] = room
	}
	for _, npc := range npcs {
                h.npcs[npc.Name] = npc
        }
	return h
}

func (h *Hub) serveConn(conn net.Conn, spawning_room world.Room) {
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	slog.Info("client connect", "event", "conn.open", "addr", addr)
	c := &Client{hub: h, conn: conn, send: make(chan string, 64),
		hp: 100, done: make(chan struct{}), room: spawning_room}
	go c.writePump()
	c.push("OK hello proto=1")
	c.readPump()
	h.removeClient(c)
	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
	}
	slog.Info("client disconnected", "event", "conn.close", "addr", addr)
}

func (h *Hub) leaveRoomLocked(c *Client) {
	if c.room.Name == "" {
		return
	}	
	for _, p := range h.clients {
		p.push("EVT ROOM PRESENCE LEAVE " + c.username)
	}
	c.room.Name = ""
}

func (h *Hub) removeClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.username] == c {
		delete(h.clients, c.username)
		h.leaveRoomLocked(c)
	}
	close(c.send)
}
