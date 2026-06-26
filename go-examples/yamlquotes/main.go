package main

import (
	"fmt"
	"log"
	"strings"

	"gopkg.in/yaml.v3"
)

// Реалізуємо власний MarshalYAML для рядків
type QuotedString string

func (qs QuotedString) MarshalYAML() (interface{}, error) {
	node := &yaml.Node{
		Kind:  yaml.ScalarNode,
		Value: string(qs),
		Tag:   "!!str",
	}
	if strings.Contains(string(qs), "&") {
		node.Style = yaml.SingleQuotedStyle // Завжди одинарні лапки
	}
	return node, nil
}

type TestYamlCustom struct {
	FirstField       QuotedString `yaml:"firstField"`
	SecondField      QuotedString `yaml:"secondField"`
	AnotherString    QuotedString `yaml:"anotherString"`
	AnotherOneString string       `yaml:anotherOneString`
}

func main() {
	someString := "trololo & qwerty"

	data := TestYamlCustom{
		FirstField:       QuotedString(someString),
		SecondField:      QuotedString("!" + someString),
		AnotherString:    QuotedString("no special chars"),
		AnotherOneString: someString,
	}

	yamlData, err := yaml.Marshal(&data)
	if err != nil {
		log.Fatalf("Error marshalling to YAML: %v", err)
	}

	fmt.Println(string(yamlData))
}
