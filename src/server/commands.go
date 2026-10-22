package main

import (
	"net"
)

type Progress struct {
	Status string
	Kills  int
}

type Log map[string]*Progress

type Client struct {
	hub       *Hub
	conn      net.Conn
	username  string
	group     *Group
	chat      chatLimiter
	send      chan string
	done      chan struct{}
	hp        int
	inventory []string
	quest     Log
	room      *Room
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
	case "WHO":
		c.handleWho()
	case "INVENTORY":
		c.handleInventory()
	case "TAKE":
		c.handleTake(args)
	case "DROP":
		c.handleDrop(args)
	case "TALK":
		c.handleTalk(args)
	case "STATUS":
		c.handleStatus()
	case "GROUP":
		c.handleGroup(args)
	case "QUEST":
		c.handleQuest(args)
	case "QUESTS":
		c.handleQuests()
	case "CHAT":
		c.handleChat(args)
	default:
		c.push("ERR 102 UNKNOWN_COMMAND")
	}
	return false
}
