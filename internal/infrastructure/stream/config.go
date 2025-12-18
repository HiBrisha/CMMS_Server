package stream

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"time"
)

type SCADARecord struct {
	Timestamp time.Time
	Tag       string
	Value     float64
}

type TESTING struct {
	ElementID int    `db:"element_id"`
	IP        string `db:"IP"`
	Status    string `db:"Status"`
}

func DynamicStruct(configPath string) (reflect.Type, error) {
	// Read the JSON configuration file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	// Parse the JSON into a map
	var config struct {
		Fields []struct {
			Name string `json:"name"`
			Type string `json:"type"`
			Tag  string `json:"tag"`
		} `json:"structure"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Use reflection to dynamically create a struct
	fields := make([]reflect.StructField, 0)
	for _, field := range config.Fields {
		var fieldType reflect.Type
		switch field.Type {
		case "int":
			fieldType = reflect.TypeOf(0)
		case "string":
			fieldType = reflect.TypeOf("")
		case "float64":
			fieldType = reflect.TypeOf(0.0)
		case "bool":
			fieldType = reflect.TypeOf(true)
		default:
			return nil, fmt.Errorf("unsupported field type: %s", field.Type)
		}

		fields = append(fields, reflect.StructField{
			Name: field.Name,
			Type: fieldType,
			Tag:  reflect.StructTag(field.Tag),
		})
	}

	// Create the struct type
	structType := reflect.StructOf(fields)
	return structType, nil
}
