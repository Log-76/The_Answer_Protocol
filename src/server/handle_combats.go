package main

import (
	"encoding/json"
	"strings"
	"log/slog"
)

type lookAttack struct {
	AttackerHp	int `json:"attacker_hp"`
	TargetHp	int `json:"target_hp"`
	Damage		int `json:"damage"`
	Status		string `json:"status"`
}

type lookStatus struct {
	Hp		int `json: "hp"`
	MaxHp		int `json: "max_hp"`
	Status		string `json:"status"`
}

func (c *Client) handleStatus() {
	status  := "healthy"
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

func (c *Client) handleTalk(arg string) {
	npc := c.hub.npcs[arg]
	if npc.Name == "" {
		c.push("ERR 404 NPC_NOT_FOUND")
		return
	}
	if npc.Role != "dialogue" {
                c.push("ERR 405 CANNOT_TALK_TO_NPC")
                return
        }
	for d := range npc.Dialogue {
		c.push(npc.Dialogue[d])
	}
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
