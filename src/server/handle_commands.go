package main

import "strings"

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
