package world

import (
	"the_answer_protocol/src/server/parsing"
	"gopkg.in/yaml.v3"
)

type Quest struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Goal        string `yaml:"goal"`
	Type        string `yaml:"type"`
	Target      string `yaml:"target"`
	Reward      string `yaml:"reward"`
	Count       int    `yaml:"count"`
	RewardItem  string `yaml:"reward_item"`
	RewardHeal  bool   `yaml:"reward_heal"`
}

type Item struct{
        Name string `yaml:"name"`
        Description string `yaml:"description"`
        Obtainable bool `yaml:"obtainable"`
}

type NPC struct{
        Name string `yaml:"name"`
        Role string `yaml:"role"`
        Description string `yaml:"description"`
        Dialogue []string `yaml:"dialogue"`
        Stats Stats `yaml:"stats"`
        Quests []string `yaml:"quests"`
}

type Stats struct{
        HP int `yaml:"hp"`
        Damage int `yaml:"damage"`
}

type World struct{
	World struct{
		Locations map[string]Room `yaml:"locations"`
		Items map[string]Item `yaml:"items"`
		Npc map[string]NPC `yaml:"npcs"`
		Quest map[string]Quest `yaml:"quests"`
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
        Items   []string  `yaml:"items"`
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

