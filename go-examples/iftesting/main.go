package main

import (
	"fmt"
)

func main() {
	testVar := 23
	testBool := true
	var insideIf int
	if testBool { 
		insideIf := 52
		fmt.Printf("testVar - %d ; insideIf - %d\n", testVar, insideIf)
	}
	fmt.Printf("testVar - %d ; insideIf - %d\n", testVar, insideIf)
}