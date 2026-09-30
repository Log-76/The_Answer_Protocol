package parsing

import (
	"os"
)

func LoadYAML(file string) ([]byte, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return data, nil
}
