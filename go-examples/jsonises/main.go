package main

import (
	"encoding/json"
	"fmt"
)

type Item struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type Data struct {
	Items []Item `json:"items"`
}

func main() {
	jsonData := `{"items":[{"name":"first","value":1},{"name":"second","value":2},{"name":"last","value":3}]}`

	var data Data
	err := json.Unmarshal([]byte(jsonData), &data)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return
	}

	fmt.Printf("len of json: %v\n", len(data.Items))

	if len(data.Items) > 0 {
		lastItem := data.Items[len(data.Items)-1]
		fmt.Printf("Last item in the array: Name=%s, Value=%d\n", lastItem.Name, lastItem.Value)
	} else {
		fmt.Println("The array is empty.")
	}
}
