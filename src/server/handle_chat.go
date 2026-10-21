package main

import (
	"log/slog"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxChatLen = 500
	chatBurst  = 5
	chatWindow = 10 * time.Second
)

type chatLimiter struct {
	times []time.Time
}

func (l *chatLimiter) allow() bool {
	now := time.Now()
	kept := l.times[:0]
	for _, t := range l.times {
		if now.Sub(t) < chatWindow {
			kept = append(kept, t)
		}
	}
	l.times = kept
	if len(l.times) >= chatBurst {
		return false
	}
	l.times = append(l.times, now)
	return true
}

func chatError(msg string) string {
	if msg == "" || !utf8.ValidString(msg) {
		return "ERR 103 INVALID_ARGUMENTS"
	}
	if len(msg) > maxChatLen {
		return "ERR 106 MESSAGE_TOO_LONG"
	}
	for _, r := range msg {
		if unicode.IsControl(r) {
			return "ERR 103 INVALID_ARGUMENTS"
		}
	}
	return ""
}

func (c *Client) handleChat(args string) {
	scope, msg, _ := strings.Cut(args, " ")
	scope = strings.ToUpper(scope)
	msg = strings.TrimSpace(msg)

	if scope != "GLOBAL" && scope != "ROOM" && scope != "GROUP" {
		c.push("ERR 103 INVALID_ARGUMENTS")
		return
	}
	if e := chatError(msg); e != "" {
		c.push(e)
		return
	}
	if !c.chat.allow() {
		slog.Warn("chat flood", "event", "abuse.chat_flood", "player", c.username,
			"addr", c.conn.RemoteAddr().String(), "limit", chatBurst, "window", chatWindow.String())
		c.push("ERR 105 RATE_LIMITED")
		return
	}
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	var recipients map[string]*Client
	switch scope {
	case "GLOBAL":
		recipients = c.hub.clients
	case "ROOM":
		recipients = c.room.Players
	case "GROUP":
		if c.group == nil {
			c.push("ERR 401 NOT_IN_GROUP")
			return
		}
		recipients = c.group.members
	}

	c.push("OK")
	ev := "EVT " + scope + " CHAT " + c.username + " " + msg
	for _, p := range recipients {
		p.push(ev)
	}
	slog.Info("chat message", "event", "chat.message", "player", c.username,
		"scope", scope, "recipients", len(recipients), "message", msg)
}
