package quest


type Quests struct{
	Quest struct{
		Questss map[string]Quest `yaml:"quests"`
	}`yaml:"world"`
}

type Quest struct{
	Name string `yaml:"name"`
	Description string `yaml:"description"`
	Goal string `yaml:"goal"`
	Type string `yaml:"type"`
	Target string `yaml:"target"`
	Reward string `yaml:"reward"`
}

func GenerateQuest(){

}