package items

type Items struct{
	Item struct{
		Itemss map[string]Item `yaml:"items"`
	}`yaml:"world"`
}

type Item struct{
	Name string `yaml:"name"`
	Description string `yaml:"description"`
	Obtainable bool `yaml:"obtainable"`
}