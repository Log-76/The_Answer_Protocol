package parsing

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type World struct {
	Name string `yaml:"name"`
}

func LoadWorld(file string) (*World, error) {
	data, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	var world World
	err = yaml.NewDecoder(data).Decode(&world)
	if err != nil {
		return nil, err
	}
	return &world, nil
}

// // Un appel de fonction doit obligatoirement être fait DANS une fonction,
// // main() ici (ou dans un test), jamais au niveau racine du fichier.
// func main() {
// 	world, err := LoadWorld("test.yaml")
// 	if err != nil {
// 		fmt.Println("Erreur:", err)
// 		return
// 	}
// 	fmt.Printf("%+v\n", world)
// }
