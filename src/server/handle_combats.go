package main

import (
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"strings"
)

type lookAttack struct {
	AttackerHp int    `json:"attacker_hp"`
	TargetHp   int    `json:"target_hp"`
	Damage     int    `json:"damage"`
	Status     string `json:"status"`
}

type lookStatus struct {
	Hp     int    `json:"hp"`
	MaxHp  int    `json:"max_hp"`
	Status string `json:"status"`
}

func (c *Client) handleStatus() {
	status := "healthy"
	if c.hp <= 0 {
		status = "dead"
	}
	reply := lookStatus{Hp: c.hp, MaxHp: 100, Status: status}
	data, err := json.Marshal(reply)
	if err != nil {
		slog.Error("marshal failed", "event", "look.marshal", "err", err)
		c.push("ERR 500 INTERNAL")
		return
	}
	c.push("OK " + string(data))
}

func (c *Client) handleAttack(s_enemy string) {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	enemy := c.hub.npcs[s_enemy]
	if enemy.Name == "" {
		c.push("ERR 404 NPC_NOT_FOUND")
		return
	}
	if enemy.Role != "enemy" {
		c.push("ERR 405 NPC_NOT_HOSTILE")
		return
	}
	if enemy.Stats.HP <= 0 {
		c.push("ERR 406 ENEMY_ALREADY_DEAD")
		return
	}
	damage := 15
	enemy.Stats.HP -= damage
	new_status := "combat"
	if enemy.Stats.HP <= 0 {
		new_status = "finished"
	}
	c.hub.npcs[s_enemy] = enemy
	c.hp -= enemy.Stats.Damage
	reply := lookAttack{AttackerHp: c.hp, TargetHp: enemy.Stats.HP, Damage: damage, Status: new_status}
	data, err := json.Marshal(reply)
	if err != nil {
		slog.Error("marshal failed", "event", "look.marshal", "err", err)
		c.push("ERR 500 INTERNAL")
		return
	}
	c.push("OK " + string(data))
}

func (h *Hub) resolveNPC(query string, candidates []string) (string, bool) {
	for _, id := range candidates {
		if strings.EqualFold(id, query) || strings.EqualFold(h.npcs[id].Name, query) {
			return id, true
		}
	}
	return "", false
}

func (c *Client) handleTalk(query string) {
	if query == "" {
		c.push("ERR 103 INVALID_ARGUMENTS")
		return
	}
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	id, ok := c.hub.resolveNPC(query, c.room.Npcs)
	if !ok {
		c.push("ERR 404 NPC_NOT_FOUND")
		return
	}
	npc := c.hub.npcs[id]
	if len(npc.Dialogue) == 0 {
		c.push("ERR 409 NPC_CANNOT_TALK")
		return
	}
	line := npc.Dialogue[rand.IntN(len(npc.Dialogue))]
	line = strings.Join(strings.Fields(line), " ")
	slog.Info("npc talk", "event", "world.talk", "player", c.username, "npc", id, "room", c.room.Id)
	c.push("OK " + line)
}

func (c *Client) handleMove(direction string) {
	direction = strings.ToLower(direction)
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	old_room := c.room.Name
	target, ok := c.room.Exits[direction]
	if !ok {
		c.push("ERR 301 NO_EXIT")
		return
	}
	c.hub.leaveRoomLocked(c)
	c.hub.enterRoomLocked(c, c.hub.rooms[target])
	slog.Info("changed room", "event", "world.move", "player", c.username, "from", old_room, "to", target)
	c.push("OK room=" + target)
}
