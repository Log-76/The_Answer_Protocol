package main

import (
	"encoding/json"
	"log/slog"
)

type lookAttack struct {
	AttackerHp	int `json:"attacker_hp"`
	TargetHp	int `json: "target_hp"`
	Damage		int `json: "damage"`
	Status		string `json:"status"`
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

func (c *Client) handleMove(direction string) {
	if direction == "" {
		c.push("ERR 301 NO_EXIT")
		return
	}
	h := c.hub
	if h.rooms[c.room.Name].Exits[direction] {
		delete(c.room, c)
		c.room = h.rooms[c.room.Name].Exits[direction]
	} else {
		c.push("ERR 301 NO_EXIT")
		return
	}
}


