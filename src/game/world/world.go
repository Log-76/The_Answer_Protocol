package world

import (
	"the_answer_protocol/src/server/parsing"
	"the_answer_protocol/src/game/world/items"
	"the_answer_protocol/src/game/world/npc"
	"the_answer_protocol/src/game/quest/quest"
	"gopkg.in/yaml.v3"
)

type World struct{
	World struct{
		Locations map[string]Room `yaml:"locations"`
		Items map[string]items.Items `yaml:"items"`
		Npc map[string]npc.NPCs `yaml:"npcs"`
		Quest map[string]quest.Quests `yaml:"quests"`
	} `yaml:"world"`
}

type Spawn struct{
	NPCType string `yaml:"npc_type"`
	Count int `yaml:"count"`
}

type Room struct{
	Name string `yaml:"name"`
	Description string `yaml:"description"`
	Exits map[string]string `yaml:"exits"`
	Spawns []Spawn  `yaml:"spawns"`
	Item   []string  `yaml:"items"`
}

func LoadWorld (file string)(*World, error){
	var world World
	dataWorld, err := parsing.LoadYAML(file)
	if err != nil{
		return nil, err
	}
	err = yaml.Unmarshal(dataWorld, &world)
	if err != nil{
		return nil, err
	}
	return &world, nil
}