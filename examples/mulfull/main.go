package main

import (
	"fmt"
	"math"

	"github.com/gitchander/overflow"
)

func main() {
	exampleMulUint64()
	exampleMulInt64()
}

func exampleMulUint64() {
	var (
		a uint64 = math.MaxUint64
		b uint64 = 2
	)
	hi, lo := overflow.Uint64Ext.MulFull(a, b)
	fmt.Println(hi, lo)
}

func exampleMulInt64() {
	var (
		a int64 = math.MinInt64
		b int64 = -1
	)
	neg, hi, lo := overflow.Int64Ext.MulFull(a, b)
	fmt.Println(neg, hi, lo)
}
