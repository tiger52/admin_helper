package main

import (
	"fmt"
)

type qwerty struct {
	qwe []struct {
		asd1 int
		asd2 int
	}
}

func main() {
	var zxc qwerty

	zxc.qwe = make([]struct{
		asd1 int
		asd2 int
	}, 2)

	zxc.qwe[0].asd1 = 123
	zxc.qwe[0].asd2 = 234

	fmt.Println(zxc)

}