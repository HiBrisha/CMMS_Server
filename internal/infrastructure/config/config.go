package config

import (
	"encoding/json"
	"os"
)

// LoadDynamicConfig reads a JSON file and unmarshals it into a map
func LoadConfig(path string) (map[string]interface{}, error) {
	var config map[string]interface{}

	// Read the JSON file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Unmarshal the JSON data into a map
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
