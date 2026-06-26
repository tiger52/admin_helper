package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	"gopkg.in/yaml.v3"
)

type APIResponse struct {
	Fact   string `json:"fact"`
	Length int    `json:"length"`
}

func main() {
	// client with timeout
	client := &http.Client{Timeout: 10 * time.Second}

	// request
	resp, err := client.Get("https://catfact.ninja/fact")
	if err != nil {
		log.Fatalf("Requesst error: %v", err)
	}
	defer resp.Body.Close()

	// check request
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Response is not 200: %d", resp.StatusCode)
	}
	fmt.Println("resp.Body - ", resp.Body)

	// deserialization, request -> json
	var apiResponse APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		log.Fatalf("Convert to JSON error: %v", err)
	}
	// fmt.Println("apiResponse - ", apiResponse)

	// json -> yaml
	yamlData, err := yaml.Marshal(&apiResponse)
	if err != nil {
		log.Fatalf("Erroe serialization into YAML: %v", err)
	}

	// yaml to file
	err = ioutil.WriteFile("fact.yaml", yamlData, 0644)
	if err != nil {
		log.Fatalf("Error while write a file: %v", err)
	}

	fmt.Println("Succefully saved file fact.yaml")
	// fmt.Printf("Received file: %s\n", apiResponse)
}
