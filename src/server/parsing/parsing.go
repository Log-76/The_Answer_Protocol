package parsing

import ("os")


func LoadYAML(file string)([]byte, error){
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return data, nil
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
