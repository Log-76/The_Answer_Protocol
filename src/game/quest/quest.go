package quest

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Quest struct{
	id int `yaml:"id"`
	Name string `yaml;"Name"`
	objective string `yaml;"objective of quest"`
	recomp int `yaml:"recomp"`
}