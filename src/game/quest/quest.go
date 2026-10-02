package quest

import ("gopkg.in/yaml.v3")

type Quest struct{
	Name string `yaml:"name"`
	Description string `yaml:"description"`
	Goal string `yaml:"goal"`
	Type string `yaml:"type"`
	Target string `yaml:"target"`
	reward int `yaml:"reward"`
}

func GenerateQuest(){

}