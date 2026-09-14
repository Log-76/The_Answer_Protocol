package world

import (
	"the_answer_protocol/src/server/parsing"
	"gopkg.in/yaml.v3"
)

type World struct{
	Id string `yaml:"id"`
	Name string `yaml:"name"`
	Description string `yaml:"description"`
	Exits []string `yaml:"exits"`
	Spawn []string `yaml:"spawn"`
	Item  []string `yaml:"item"`
}

func LoadWorld (file string)(*World, error){
	dataWorld, err := parsing.LoadYAML(file)
	if err != nil{
		return nil, err
	}
	return dataWorld
}