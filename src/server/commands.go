package main

import (
	"net"
	"the_answer_protocol/src/world"
)

type Client struct {
	hub        *Hub
	conn       net.Conn
	username   string
	group_name string
	send       chan string
	done       chan struct{}
	hp         int
	inventory  []string
	quest      []string
	room       world.Room
}

func (c *Client) handleCommand(cmd string, args string) (shouldClose bool) {
	if c.username == "" && cmd != "CONNECT" && cmd != "QUIT" {
		c.push("ERR 101 NOT_CONNECTED")
		return false
	}
	switch cmd {
	case "CONNECT":
		c.handleConnection(args)
	case "QUIT":
		c.handleQuit()
		return true
	case "LOOK":
		c.handleLook()
	case "ATTACK":
		c.handleAttack(args)
	case "MOVE":
		c.handleMove(args)
	default:
		c.push("ERR 102 UNKNOWN_COMMAND")
	}
	return false
}
