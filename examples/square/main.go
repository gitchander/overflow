package main

import (
	"fmt"

	"github.com/gitchander/overflow"
)

func main() {
	fmt.Println(overflow.Uint.Square(4294967295))
	fmt.Println(overflow.Uint.Square(4294967296))
}
