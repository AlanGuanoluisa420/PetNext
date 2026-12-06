package storage

import (
	"encoding/json"
	"os"
)

// LoadData carga información desde un archivo JSON.
func LoadData(file string, target interface{}) error {

	data, err := os.ReadFile(file)

	if err != nil {
		return err
	}

	return json.Unmarshal(data, target)
}

// SaveData guarda información en un archivo JSON.
func SaveData(file string, data interface{}) error {

	content, err := json.MarshalIndent(
		data,
		"",
		" ",
	)

	if err != nil {
		return err
	}

	return os.WriteFile(
		file,
		content,
		0644,
	)
}
