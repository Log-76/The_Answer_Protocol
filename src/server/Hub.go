package main

import (
	"net"
	"sync"
	"time"
	"log/slog"
)

type Hub struct {
	startRoom	*Room
	rooms   map[string]*Room
	npcs    map[string]*NPC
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
	items       []*Item
	npcs        []*NPC
}

func NewHub(rooms []*Room) *Hub {
	h := &Hub{
		rooms:   make(map[string]*Room),
		npcs:    make(map[string]*NPC),
		clients: make(map[string]*Client),
		groups:  make(map[string]*Group),
	}
	for _, room := range rooms {
		h.rooms[room.id] = room
	}
	return h
}

func (h *Hub) serveConn(conn net.Conn) {
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	slog.Info("client connect", "event", "conn.open", "addr", addr)
	c := &Client{hub: h, conn: conn, send: make(chan string, 64),
		hp: 100, done: make(chan struct{})}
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
	if c.room == nil {
		return
	}
	delete(c.room.players, c.username)
	for _, p := range c.room.players {
		p.push("EVT ROOM PRESENCE LEAVE " + c.username)
	}
	c.room = nil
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
