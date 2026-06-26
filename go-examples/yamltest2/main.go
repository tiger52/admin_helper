package main

import (
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v3"
	"log"
)

// Structs to represent the JSON and YAML data
type Group struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description" yaml:"description,omitempty"`
	FieldList   map[string]interface{} `json:"fieldList" yaml:"fieldList,omitempty"`
}

type Data struct {
	SomeGroups []Group `json:"some_groups" yaml:"some_groups"`
}

func main() {
	// Your JSON data as a string
	jsonData := `{
  "some_groups": [
    {
      "name": "trololo",
      "description": "trololo"
    },
    {
      "name": "qwerty",
      "description": "qwerty"
    },
	{
	  "name": "without_description",
	  "fieldlist": {
        "param1": "text1",
        "paramN": "textN"
	  }
	}
  ]
}`

	// 1. Unmarshal JSON into a Go struct
	var data Data
	err := json.Unmarshal([]byte(jsonData), &data)
	if err != nil {
		log.Fatalf("Error unmarshalling JSON: %v", err)
	}

	// 2. Marshal the Go struct into YAML
	yamlData, err := yaml.Marshal(&data)
	if err != nil {
		log.Fatalf("Error marshalling to YAML: %v", err)
	}

	// Print the resulting YAML string
	fmt.Println(string(yamlData))

	// ===== Test without pre JSON
	var data2 Data
	data2.SomeGroups = make([]Group, 2)

	data2.SomeGroups[0].Name = "panda"
	data2.SomeGroups[1].Name = "wolf"

	yamlData2, err := yaml.Marshal(&data2)
	if err != nil {
		log.Fatalf("Error marshalling data2 to YAML: %v", err)
	}

	fmt.Println(string(yamlData2))


}

