package main

import (
	"math/big"
)

type bigInt = big.Int

func bigNew() *bigInt {
	return new(bigInt)
}

func bigNewUint(x uint64) *bigInt {
	a := bigNew()
	a.SetUint64(x)
	return a
}

func bigNewInt(x int64) *bigInt {
	return big.NewInt(x)
}

// x == y
func bigEqual(x, y *bigInt) bool {
	return x.Cmp(y) == 0
}

// x != y
func bigNotEqual(x, y *bigInt) bool {
	return x.Cmp(y) != 0
}

// x < y
func bigLess(x, y *bigInt) bool {
	return x.Cmp(y) == -1
}

// x > y
func bigMore(x, y *bigInt) bool {
	return x.Cmp(y) == +1
}

// quo = x / y
// rem = x % y
func bigQuoRem(x, y *bigInt, quo, rem *bigInt) {
	quo.QuoRem(x, y, rem)
}
