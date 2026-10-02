package items

type Item struct{
	Name string `yaml:"name"`
	Description string `yaml:"description"`
	Obtainable bool `yaml:"obtainable"`
}