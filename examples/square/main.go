package main

import (
	"fmt"
	"math"

	"github.com/gitchander/overflow"
)

func main() {
	// exampleSquare()
	// exampleInvert()
	testMul()
}

func exampleSquare() {
	c := overflow.Uint

	fmt.Println(c.Square(4294967295))
	fmt.Println(c.Square(4294967296))
}

func exampleInvert() {
	c := overflow.Int8

	fmt.Println(c.Inverse(1))
	fmt.Println(c.Inverse(-1))
	fmt.Println(c.Inverse(127))
	fmt.Println(c.Inverse(-127))
	fmt.Println(c.Inverse(-128))

	fmt.Println(overflow.Int.Inverse(math.MaxInt))
	fmt.Println(overflow.Int.Inverse(math.MinInt + 1))
	fmt.Println(overflow.Int.Inverse(math.MinInt))
}

func makeInt8(a int8) int8 {
	return a
}

func testMul() {
	fmt.Printf("%b\n", uint8(makeInt8(-128)))
	fmt.Printf("%b\n", uint8(makeInt8(-127)))
	fmt.Printf("%b\n", uint8(makeInt8(-1)))
	fmt.Printf("%08b\n", uint8(makeInt8(0)))
	fmt.Printf("%08b\n", uint8(makeInt8(127)))

	var a uint8
	//a = 0b10000000
	//a = 0b10000000 + 1
	a = 0b01111111
	fmt.Println(a)
	b := int8(a)
	fmt.Println(-b)
}
