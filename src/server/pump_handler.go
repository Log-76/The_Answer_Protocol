package main

import (
	"strings"
	"fmt"
	"bufio"
)

func (c *Client) readPump() {
	scanner := bufio.NewScanner(c.conn)
	scanner.Buffer(make([]byte, 0, 1024), 1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		cmd, rest, _ := strings.Cut(line, " ")
		if c.handleCommand(strings.ToUpper(cmd), rest) {
			return
		}
	}
}

func (c *Client) writePump() {
	defer close(c.done)
	for msg := range c.send {
		if _, err := fmt.Fprintf(c.conn, "%s\n", msg); err != nil {
			return
		}
	}
}

func (c *Client) push(msg string) {
	select {
	case c.send <- msg:
	default:
	}
}
