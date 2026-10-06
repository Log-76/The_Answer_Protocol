package main

import (
	"strings"
	"encoding/json"
	"log/slog"
)

type roomView struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

type lookReply struct {
	Room    roomView `json:"room"`
	Items   []string `json:"items"`
	Players []string `json:"players"`
	NPC	[]string `json: "Spawns"`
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
	if r.Name == "" {
		c.push("ERR 500 NOT_IN_ROOM")
		return
	}

	reply := lookReply{
		Room: roomView{ID: r.Name, Name: r.Name, Description: r.Description, Exits: r.Exits},
		Items:   []string{},
		Players: []string{},
		NPC:	 []string{},
	}
	for _, it := range r.Items {
		reply.Items = append(reply.Items, it)
	}
	for _, p := range c.hub.clients {
		reply.Players = append(reply.Players, p.username)
	}
	for _, n := range r.Spawns {
		reply.NPC = append(reply.NPC, n.NPCType)
	}
	data, err := json.Marshal(reply)
	if err != nil {
		slog.Error("marshal failed", "event", "look.marshal", "err", err)
		c.push("ERR 500 INTERNAL")
		return
	}
	c.push("OK " + string(data))
}
