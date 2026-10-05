package npc

type NPCs struct{
	NPC struct{
		Npc map[string]NPC `yaml:"npcs"`
	}`yaml:"world"`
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