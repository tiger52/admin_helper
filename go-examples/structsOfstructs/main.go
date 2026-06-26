package main

import "fmt"

type SomeStuffProfile struct{
    firstField  string `yaml:"firstField"`
    secondField string `yaml:"secondField"`
}
type AnotherStuffProfile struct{
    firstField  string `yaml:"firstField"`
    secondField string `yaml:"secondField"`
}

// Define the anonymous struct type inside GlobalStruct
type GlobalStruct struct {
    SomethingGlobal []struct {
        SomeStuff    []SomeStuffProfile  `yaml:"someStuff"`
        AnotherStuff []AnotherStuffProfile `yaml:"anotherStuff"`
    } `yaml:"globalStruct"`
}

func main() {
    var g GlobalStruct
    g.SomethingGlobal = append(g.SomethingGlobal, struct {
        SomeStuff    []SomeStuffProfile
        AnotherStuff []AnotherStuffProfile
    }{})

	fmt.Printf("Len: %d\n", len(g.SomethingGlobal))
	fmt.Printf("0-й елемент: %+v\n", g.SomethingGlobal[0])
}
