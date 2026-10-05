package main

import (
	"bufio"
	"log/slog"
	"fmt"
	"strings"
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
		rest = strings.TrimSpace(rest)
		if c.handleCommand(strings.ToUpper(cmd), rest) {
			return
		}
	}
	if err := scanner.Err(); err != nil {
		slog.Warn("read error", "event", "conn.read_error",
			"addr", c.conn.RemoteAddr().String(), "err", err)
		c.push("ERR 104 LINE_TOO_LONG")
	 } else {
		 slog.Info("connection read ended", "event", "conn.read_end",
		 "addr", c.conn.RemoteAddr().String(), "err", err)
		}
}

func (c *Client) writePump() {
	defer close(c.done)
	for msg := range c.send {
		if _, err := fmt.Fprintf(c.conn, "%s\n", msg); err != nil {
			c.conn.Close()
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
