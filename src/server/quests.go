package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"the_answer_protocol/src/world"
)

const (
	questActive    = "active"
	questCompleted = "completed"
	playerMaxHP    = 100
)

func questKind(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "fetch", "collect", "gather":
		return "fetch"
	case "kill", "defeat", "hunt", "slay":
		return "kill"
	case "talk", "find", "visit", "explore", "multi_stage":
		return "talk"
	}
	return ""
}

func questCount(q world.Quest) int {
	if q.Count > 0 {
		return q.Count
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Goal)); err == nil && n > 0 {
		return n
	}
	return 1
}

func countItem(list []string, id string) int {
	n := 0
	for _, it := range list {
		if it == id {
			n++
		}
	}
	return n
}

func (h *Hub) validateQuests() error {
	for id, q := range h.quests {
		switch questKind(q.Type) {
		case "fetch":
			if _, ok := h.items[q.Target]; !ok {
				return fmt.Errorf("quest %q: unknown item target %q", id, q.Target)
			}
		case "kill", "talk":
			if _, ok := h.npcs[q.Target]; !ok {
				return fmt.Errorf("quest %q: unknown npc target %q", id, q.Target)
			}
		default:
			return fmt.Errorf("quest %q: unknown type %q (expected fetch, kill or talk)", id, q.Type)
		}
		if q.RewardItem != "" {
			if _, ok := h.items[q.RewardItem]; !ok {
				return fmt.Errorf("quest %q: unknown reward_item %q", id, q.RewardItem)
			}
		}
	}
	for npcID, npc := range h.npcs {
		for _, qid := range npc.Quests {
			if _, ok := h.quests[qid]; !ok {
				return fmt.Errorf("npc %q: unknown quest %q", npcID, qid)
			}
		}
	}
	return nil
}

type questReply struct {
	QuestID     string `json:"quest_id"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description"`
	Reward      string `json:"reward"`
	Status      string `json:"status"`
	Progress    string `json:"progress,omitempty"`
}

type questSummary struct {
	QuestID  string `json:"quest_id"`
	Status   string `json:"status"`
	Progress string `json:"progress,omitempty"`
}

func (c *Client) pushOK(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		slog.Error("marshal failed", "event", "quest.marshal", "err", err)
		c.push("ERR 500 INTERNAL")
		return
	}
	c.push("OK " + string(data))
}

func (c *Client) questProgressLocked(q world.Quest, p *Progress) (have, need int) {
	need = questCount(q)
	switch questKind(q.Type) {
	case "fetch":
		have = countItem(c.inventory, q.Target)
	case "kill", "talk":
		have = p.Kills
	}
	if have > need {
		have = need
	}
	return have, need
}

func (c *Client) pickQuestLocked(npc world.NPC) (string, bool) {
	firstNew := ""
	for _, id := range npc.Quests {
		if _, ok := c.hub.quests[id]; !ok {
			continue
		}
		p := c.quest[id]
		switch {
		case p == nil:
			if firstNew == "" {
				firstNew = id
			}
		case p.Status == questActive:
			return id, true
		}
	}
	return firstNew, firstNew != ""
}

func (c *Client) completeQuestLocked(id string, q world.Quest) {
	if questKind(q.Type) == "fetch" {
		for i := 0; i < questCount(q); i++ {
			c.inventory, _ = removeOne(c.inventory, q.Target)
		}
	}
	item := q.RewardItem
	if item == "" {
		item = q.Reward
	}
	if _, isItem := c.hub.items[item]; isItem {
		c.inventory = append(c.inventory, item)
	}
	if q.RewardHeal {
		c.hp = playerMaxHP
	}
	c.quest[id].Status = questCompleted
	slog.Info("quest completed", "event", "quest.complete", "player", c.username, "quest", id, "reward", q.Reward)
}

func (c *Client) handleQuest(query string) {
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
	id, ok := c.pickQuestLocked(c.hub.npcs[n.ID])
	if !ok {
		c.push("ERR 406 NO_QUEST_AVAILABLE")
		return
	}
	q := c.hub.quests[id]

	if c.quest == nil {
		c.quest = make(Log)
	}
	p := c.quest[id]
	if p == nil {
		p = &Progress{Status: questActive}
		c.quest[id] = p
		slog.Info("quest accepted", "event", "quest.accept", "player", c.username, "quest", id, "npc", n.ID)
	}

	have, need := c.questProgressLocked(q, p)
	if have >= need {
		c.completeQuestLocked(id, q)
		have = need
	}
	c.pushOK(questReply{
		QuestID:     id,
		Name:        q.Name,
		Description: q.Description,
		Reward:      q.Reward,
		Status:      p.Status,
		Progress:    fmt.Sprintf("%d/%d", have, need),
	})
}

func (c *Client) handleQuests() {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()

	ids := make([]string, 0, len(c.quest))
	for id := range c.quest {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	list := []questSummary{}
	for _, id := range ids {
		p := c.quest[id]
		s := questSummary{QuestID: id, Status: p.Status}
		if p.Status == questActive {
			have, need := c.questProgressLocked(c.hub.quests[id], p)
			s.Progress = fmt.Sprintf("%d/%d", have, need)
		}
		list = append(list, s)
	}
	c.pushOK(list)
}

func (c *Client) questOnKillLocked(npcID string) {
	c.addProgressLocked("kill", npcID)
	if c.group == nil {
		return
	}
	for _, m := range c.group.members {
		if m != c && m.room == c.room {
			m.addProgressLocked("kill", npcID)
		}
	}
}

func (c *Client) questOnTalkLocked(npcID string) {
	c.addProgressLocked("talk", npcID)
}

func (c *Client) addProgressLocked(kind, targetID string) {
	for id, p := range c.quest {
		if p.Status != questActive {
			continue
		}
		q := c.hub.quests[id]
		if questKind(q.Type) != kind || q.Target != targetID || p.Kills >= questCount(q) {
			continue
		}
		p.Kills++
		slog.Info("quest progress", "event", "quest.progress", "player", c.username,
			"quest", id, "count", p.Kills, "goal", questCount(q))
	}
}
