package main

import (
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
)

func (c *Client) handleInventory() {
	result := []string{}
	for item := range c.inventory {
		result = append(result, c.inventory[item])
	}
	data, err := json.Marshal(result)
	if err != nil {
		slog.Error("marshal failed", "event", "look.marshal", "err", err)
		c.push("ERR 500 INTERNAL")
		return
	}
	c.push("OK " + string(data))
}

func removeOne(list []string, id string) ([]string, bool) {
	i := slices.Index(list, id)
	if i == -1 {
		return list, false
	}
	return slices.Delete(list, i, i+1), true
}

func (h *Hub) resolveItem(query string, candidates []string) (string, bool) {
	for _, id := range candidates {
		if strings.EqualFold(id, query) || strings.EqualFold(h.items[id].Name, query) {
			return id, true
		}
	}
	return "", false
}

func (c *Client) handleTake(query string) {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	id, ok := c.hub.resolveItem(query, c.room.Items)
	if !ok || !c.hub.items[id].Obtainable {
		c.push("ERR 404 ITEM_NOT_FOUND")
		return
	}
	c.room.Items, _ = removeOne(c.room.Items, id)
	c.inventory = append(c.inventory, id)
	slog.Info("item taken", "event", "world.take", "player", c.username, "item", id, "room", c.room.Id)
	c.push("OK taken=" + id)
}

func (c *Client) handleDrop(item string) {
	c.hub.mu.Lock()
        defer c.hub.mu.Unlock()
        id, ok := c.hub.resolveItem(item, c.inventory)
        if !ok  {
                c.push("ERR 404 ITEM_NOT_IN_INVENTORY")
                return
        }
	c.inventory, _ = removeOne(c.inventory, id)
	c.room.Items = append(c.room.Items, id)
        slog.Info("item dropped", "event", "world.drop", "player", c.username, "item", id, "room", c.room.Id)
        c.push("OK dropped=" + id)
}
