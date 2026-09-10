package world

import (
	"the_answer_protocol/src/server/parsing"
	"gopkg.in/yaml.v3"
)

type world struct{
	Id string `yaml:"id"`
	Name string `yaml:"name"`
	Description string `yaml:"description"`
	Exits []string `yaml:"exits"`
	Spawn []string `yaml:"spawn"`
	Item  []string `yaml:"item"`
}

func LoadWorld (file string)(*world, error){
	dataWorld, err := parsing.LoadYAML(file)
	
}