package world

import (
	"parsing"
	
	"gopkg.in/yaml.v3"
)

type world struct{
	Id string `yaml:"id"`
	Name string `yaml:"name"`
	Description string `yaml:"description"`
}
