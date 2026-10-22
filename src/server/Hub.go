package main

import (
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"the_answer_protocol/src/world"
	"time"
)

var npcRespawnDelay = 30 * time.Second

type Hub struct {
	mu        sync.Mutex
	startRoom *Room
	rooms     map[string]*Room
	npcs      map[string]world.NPC
	items     map[string]world.Item
	clients   map[string]*Client
	quests    map[string]world.Quest
	groups    map[string]*Group
	nextGroup int
}

type NPCInstance struct {
	ID        string
	HP        int
	Dead      bool
	RespawnAt time.Time
}

type Room struct {
	Id, Name, Description string
	Exits                 map[string]string
	Players               map[string]*Client
	Items                 []string
	Npcs                  []*NPCInstance
}

func NewHub(defs map[string]world.Room, npcDefs map[string]world.NPC, startID string, itemDefs map[string]world.Item, questDefs map[string]world.Quest) (*Hub, error) {
	h := &Hub{
		rooms:   make(map[string]*Room),
		npcs:    npcDefs,
		items:   itemDefs,
		quests:  questDefs,
		clients: make(map[string]*Client),
		groups:  make(map[string]*Group),
	}
	for id, d := range defs {
		r := &Room{
			Id: id, Name: d.Name, Description: d.Description,
			Exits:   d.Exits,
			Players: make(map[string]*Client),
			Items:   append([]string(nil), d.Items...),
		}
		for _, s := range d.Spawns {
			if _, ok := npcDefs[s.NPCType]; !ok {
				return nil, fmt.Errorf("room %q: unknown npc_type %q", id, s.NPCType)
			}
			for i := 0; i < max(1, s.Count); i++ {
				r.Npcs = append(r.Npcs, &NPCInstance{ID: s.NPCType, HP: npcDefs[s.NPCType].Stats.HP})
			}

		}
		h.rooms[id] = r
	}
	for id, r := range h.rooms {
		for dir, target := range r.Exits {
			if _, ok := h.rooms[target]; !ok {
				return nil, fmt.Errorf("room %q: exit %q -> unknown room %q", id, dir, target)
			}
		}
	}
	start, ok := h.rooms[startID]
	if !ok {
		return nil, fmt.Errorf("start room %q not found", startID)
	}
	h.startRoom = start
	if err := h.validateQuests(); err != nil {
		return nil, err
	}
	return h, nil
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

func (h *Hub) enterRoomLocked(c *Client, r *Room) {
	for _, p := range r.Players {
		p.push("EVT ROOM PRESENCE ENTER " + c.username)
	}
	r.Players[c.username] = c
	c.room = r
}

func (h *Hub) leaveRoomLocked(c *Client) {
	if c.room == nil {
		return
	}
	delete(c.room.Players, c.username)
	for _, p := range c.room.Players {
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
		h.broadcastStatsLocked(
	}
	h.leaveGroupLocked(c)
	for _, g := range h.groups {
		delete(g.invited, c.username)
	}
	close(c.send)
}

func (h *Hub) refreshNPC(n *NPCInstance) {
	if n.Dead && time.Now().After(n.RespawnAt) {
		n.Dead = false
		n.HP = h.npcs[n.ID].Stats.HP
	}
}

func (h *Hub) findNPC(query string, r *Room) *NPCInstance {
	var dead *NPCInstance
	for _, n := range r.Npcs {
		if !strings.EqualFold(n.ID, query) && !strings.EqualFold(h.npcs[n.ID].Name, query) {
			continue
		}
		h.refreshNPC(n)
		if !n.Dead {
			return n
		}
		if dead == nil {
			dead = n
		}
	}
	return dead
}
