package main

import (
	"strings"
	"encoding/json"
	"log/slog"
	"sort"
)

type roomView struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

type lookReply struct {
	Room    roomView `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

func (c *Client) handleConnection(username string) {
	if c.username != "" {
		c.push("ERR 202 ALREADY_CONNECTED")
		return
	}
	if username == "" || strings.ContainsAny(username, " \t") {
		c.push("ERR 203 INVALID_USERNAME")
		return
	}
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	if _, exists := c.hub.clients[username]; exists {
		c.push("ERR 201 NAME_IN_USE")
		return
	}
	c.username = username
	c.hub.clients[username] = c
	c.push("OK connected")
}

func (c *Client) handleQuit() {
	c.push("OK bye")
}

func (c *Client) handleLook() {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()

	r := c.room
	if r == nil {
		c.push("ERR 500 NOT_IN_ROOM")
		return
	}

	reply := lookReply{
		Room: roomView{ID: r.id, Name: r.name, Description: r.description, Exits: r.exits},
		Players: []string{},
		Items:   []string{},
		NPCs:    []string{},
	}
	for name := range r.players {
		reply.Players = append(reply.Players, name)
	}
	sort.Strings(reply.Players)
	for _, it := range r.items {
		reply.Items = append(reply.Items, it.Name)
	}
	for _, n := range r.npcs {
		reply.NPCs = append(reply.NPCs, n.Name)
	}

	data, err := json.Marshal(reply)
	if err != nil {
		slog.Error("marshal failed", "event", "look.marshal", "err", err)
		c.push("ERR 500 INTERNAL")
		return
	}
	c.push("OK " + string(data))
}
