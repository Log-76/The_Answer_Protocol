package quest

import ("gopkg.in/yaml.v3")

type Quest struct{
	Id int `yaml:"id"`
	Name string `yaml:"name"`
	Type string `yaml:"typequest"`
	Objective string `yaml:"objective"`
	Recomp int `yaml:"recomp"`
	Npc string `yaml:"pnj"`
	Status string
}

func GenerateQuest(){

}