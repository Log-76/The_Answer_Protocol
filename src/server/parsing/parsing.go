package parsing

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Data struct {
	Name string `yaml:"name"`
}

func LoadYAML(file string) (*Data, error) {
	data, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	var data2 Data
	err = yaml.NewDecoder(data).Decode(&data2)
	if err != nil {
		return nil, err
	}
	return &data2, nil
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
