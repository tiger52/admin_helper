package main

import (
	"time"
	"fmt"
)

func main() {
	fmt.Println("before timer", time.Now())
	time.Sleep(2 * time.Second)
	fmt.Printf("after  timer %v\n", time.Now())
}
