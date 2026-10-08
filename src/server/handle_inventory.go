package main

import (
	"encoding/json"
	"log/slog"
	"slices"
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

func (c *Client) handleTake(item string) {
	r := c.room
	if r == nil {
		c.push("ERR 500 NOT_IN_ROOM")
		return
	}
	new_items, err := removeOne(r.Items, item)
	if err == false {
		c.push("ERR 404 ITEM_NOT_FOUND")
		return
	}
	c.inventory = append(c.inventory, item)
	r.Items = new_items
	c.push("OK taken=" + item)
}

func (c *Client) handleDrop(item string) {
	r := c.room
	if r == nil {
		c.push("ERR 500 NOT_IN_ROOM")
		return
	}
	new_item, err := removeOne(c.inventory, item)
	if err == false {
		c.push("ERR 404 ITEM_NOT_IN_INVENTORY")
		return
	}
	r.Items = append(r.Items, item)
	c.inventory = new_item
	c.push("OK dropped=" + item)
}
