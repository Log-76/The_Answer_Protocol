package main

import (
	"log/slog"
	"net"
	"os"
)

type Client struct {
	hub	*Hub
	conn	net.Conn
	username	string
	group_name	string
	send	chan string
	hp	int
	inventory	[]string
	quest	[]string
	room	*Room
}

func (c *Client)response(str string) {



func (c *Client)handle_command(cmd string, args[]string) (shouldClose bool) {
        switch cmd {
                case "CONNECT":
			c.handle_connection(args)
                case "LOOK":
			c.handle_look(args)
                case "MOVE":
			c.handle_move(args)
                case "CHAT":
			c.handle_chat(args)
                case "TAKE":
			c.handle_take(args)
                case "DROP":
			c.handle_drop(args)
                case "INVENTORY":
			c.handle_inventory(args)
                case "TALK":
			c.handle_talk(args)
                case "ATTACK":
			c.handle_attack(args)
		case "STATUS":
			c.handle_status(args)
                case "QUEST":
			c.handle_quest(args)
                case "QUESTS":
			c.handle_quests(args)
                case "WHO":
			c.handle_who(args)
                case "GROUP":
			c.handle_group(args)
                case "QUIT":
			c.handle_quit(args)
		default:
			c.response("Invalid command provided")
	}
	return false
}
