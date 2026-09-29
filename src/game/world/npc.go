package npc

type NPC struct{
	Name string `yaml:"name"`
	Role string `yaml:"role"`
	Description string `yaml:"description"`
	Dialogue string `yaml:"dialogue"`
	Stats map[string]stats `yaml:"stats"`
}