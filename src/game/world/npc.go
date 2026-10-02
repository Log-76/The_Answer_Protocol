package npc

import(
	"the_answer_protocol/src/game/quest/quest"
)


type NPC struct{
	Name string `yaml:"name"`
	Role string `yaml:"role"`
	Description string `yaml:"description"`
	Dialogue string `yaml:"dialogue"`
	Stats map[string]Stats `yaml:"stats"`
	Quests []quest.Quests `yaml:"quests"`
}

type Stats struct{
	HP int `yaml:"hp"`
	Damage int `yaml:"damage"`
}