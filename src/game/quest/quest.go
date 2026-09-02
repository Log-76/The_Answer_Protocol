package quest

import ("gopkg.in/yaml.v3")

type Quest struct{
	Id int `yaml:"id"`
	Name string `yaml:"name"`
	Objective string `yaml:"objective of quest"`
	Recomp int `yaml:"recomp"`
}