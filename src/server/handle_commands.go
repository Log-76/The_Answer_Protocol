package main

import (
	"encoding/json"
	"log/slog"
	"sort"
	"strconv"
	"strings"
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
	c.hub.enterRoomLocked(c, c.hub.startRoom)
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
		Room:    roomView{ID: r.Id, Name: r.Name, Description: r.Description, Exits: r.Exits},
		Items:   append([]string{}, r.Items...),
		Players: []string{},
		NPCs:    []string{},
	}
	for name := range r.Players {
		reply.Players = append(reply.Players, name)
	}
	for _, n := range r.Npcs {
		c.hub.refreshNPC(n)
		if !n.Dead {
			reply.NPCs = append(reply.NPCs, n.ID)
		}
	}
	sort.Strings(reply.Players)
	data, err := json.Marshal(reply)
	if err != nil {
		slog.Error("marshal failed", "event", "look.marshal", "err", err)
		c.push("ERR 500 INTERNAL")
		return
	}
	c.push("OK " + string(data))
}

func (c *Client) handleWho() {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	r := c.room
	if r == nil {
		c.push("ERR 500 NOT_IN_ROOM")
		return
	}
	c.push("OK players=" + strconv.Itoa(len(r.Players)))
}
