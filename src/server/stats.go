package main

import "strconv"

func (h *Hub) broadcastStatsLocked() {
	ev := "EVT STATS players=" + strconv.Itoa(len(h.clients))
	for _, p := range h.clients {
		p.push(ev)
	}
}
