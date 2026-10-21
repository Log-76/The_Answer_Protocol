package main

import (
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"time"
	"fmt"
	"strings"
)

const (
	playerRespawnHP = 50
	playerDamage    = 15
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

func (c *Client) handleAttack(query string) {
	if query == "" {
		c.push("ERR 103 INVALID_ARGUMENTS")
		return
	}
	h := c.hub
	h.mu.Lock()
	defer h.mu.Unlock()
	n := h.findNPC(query, c.room)
	if n == nil {
		c.push("ERR 404 NPC_NOT_FOUND")
		return
	}
	def := h.npcs[n.ID]
	if def.Role != "enemy" {
		c.push("ERR 405 NPC_NOT_HOSTILE")
		return
	}
	if n.Dead {
		c.push("ERR 410 ENEMY_ALREADY_DEAD")
		return
	}
	room := c.room
	status := "combat"
	n.HP -= playerDamage
	if n.HP <= 0 {
		n.HP = 0
		n.Dead = true
		n.RespawnAt = time.Now().Add(npcRespawnDelay)
		status = "finished"
		slog.Info("npc killed", "event", "world.npc_killed", "player", c.username, "npc", n.ID, "room", room.Id)
		c.questOnKillLocked(n.ID)
	} else {
		c.hp -= def.Stats.Damage
		if c.hp <= 0 {
			status = "defeated"
		}
	}
	ev := fmt.Sprintf("EVT ROOM COMBAT %s %s %d %d %s", c.username, n.ID, playerDamage, n.HP, status)
	for name, p := range room.Players {
		if name != c.username {
			p.push(ev)
		}
	}
	if status == "defeated" {
		slog.Info("player defeated", "event", "world.player_defeated", "player", c.username, "npc", n.ID, "room", room.Id)
		h.leaveRoomLocked(c)
		c.hp = playerRespawnHP
		h.enterRoomLocked(c, h.startRoom)
	}
	slog.Info("combat round", "event", "world.combat", "player", c.username, "npc", n.ID,
		"damage", playerDamage, "npc_hp", n.HP, "player_hp", c.hp, "status", status)
	reply := lookAttack{AttackerHp: c.hp, TargetHp: n.HP, Damage: playerDamage, Status: status}
	data, err := json.Marshal(reply)
	if err != nil {
		slog.Error("marshal failed", "event", "attack.marshal", "err", err)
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

	n := c.hub.findNPC(query, c.room)
	if n == nil || n.Dead {
		c.push("ERR 404 NPC_NOT_FOUND")
		return
	}
	dialogue := c.hub.npcs[n.ID].Dialogue
	if len(dialogue) == 0 {
		c.push("ERR 409 NPC_CANNOT_TALK")
		return
	}
	line := dialogue[rand.IntN(len(dialogue))]
	line = strings.Join(strings.Fields(line), " ")
	slog.Info("npc talk", "event", "world.talk", "player", c.username, "npc", n.ID, "room", c.room.Id)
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
