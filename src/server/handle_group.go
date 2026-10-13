package main

import (
	"fmt"
	"sort"
	"strings"
)

type Group struct {
	id      string
	leader  string
	members map[string]*Client
	invited map[string]bool
}

func (c *Client) handleGroup(args string) {
	sub, rest, _ := strings.Cut(args, " ")
	rest = strings.TrimSpace(rest)

	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()

	switch strings.ToUpper(sub) {
	case "CREATE":
		c.groupCreateLocked()
	case "INVITE":
		c.groupInviteLocked(rest)
	case "JOIN":
		c.groupJoinLocked(rest)
	case "LEAVE":
		c.groupLeaveLocked()
	default:
		c.push("ERR 103 INVALID_ARGUMENTS")
	}
}

func (c *Client) groupCreateLocked() {
	if c.group != nil {
		c.push("ERR 402 ALREADY_IN_GROUP")
		return
	}
	h := c.hub
	h.nextGroup++
	g := &Group{
		id:      fmt.Sprintf("grp.%d", h.nextGroup),
		leader:  c.username,
		members: map[string]*Client{c.username: c},
		invited: make(map[string]bool),
	}
	h.groups[g.id] = g
	c.group = g
	c.push("OK group=" + g.id)
}

func (c *Client) groupInviteLocked(target string) {
	if target == "" {
		c.push("ERR 103 INVALID_ARGUMENTS")
		return
	}
	g := c.group
	if g == nil {
		c.push("ERR 401 NOT_IN_GROUP")
		return
	}
	other, ok := c.hub.clients[target]
	if !ok {
		c.push("ERR 407 PLAYER_NOT_FOUND")
		return
	}
	if other.group != nil {
		c.push("ERR 402 ALREADY_IN_GROUP")
		return
	}
	g.invited[target] = true
	other.push("EVT GROUP INVITE " + g.leader)
	c.push("OK")
}

func (c *Client) groupJoinLocked(leaderName string) {
	if leaderName == "" {
		c.push("ERR 103 INVALID_ARGUMENTS")
		return
	}
	if c.group != nil {
		c.push("ERR 402 ALREADY_IN_GROUP")
		return
	}
	leader, ok := c.hub.clients[leaderName]
	if !ok || leader.group == nil || !leader.group.invited[c.username] {
		c.push("ERR 408 GROUP_NOT_FOUND")
		return
	}
	g := leader.group
	delete(g.invited, c.username)
	for _, m := range g.members {
		m.push("EVT GROUP JOIN " + c.username)
	}
	g.members[c.username] = c
	c.group = g
	c.push("OK group=" + g.id)
}

func (c *Client) groupLeaveLocked() {
	if c.group == nil {
		c.push("ERR 401 NOT_IN_GROUP")
		return
	}
	c.hub.leaveGroupLocked(c)
	c.push("OK")
}

func (h *Hub) leaveGroupLocked(c *Client) {
	g := c.group
	if g == nil {
		return
	}
	delete(g.members, c.username)
	c.group = nil
	if len(g.members) == 0 {
		delete(h.groups, g.id)
		return
	}
	if g.leader == c.username {
		names := make([]string, 0, len(g.members))
		for n := range g.members {
			names = append(names, n)
		}
		sort.Strings(names)
		g.leader = names[0]
	}
	for _, m := range g.members {
		m.push("EVT GROUP LEAVE " + c.username)
	}
}
