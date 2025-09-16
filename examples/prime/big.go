package prime

import (
	"math/big"
)

//------------------------------------------------------------------------------

type bigInt = big.Int

func bigNew() *bigInt {
	return new(bigInt)
}

func bigNewInt(x int64) *bigInt {
	return big.NewInt(x)
}

func bigNewUint64(x uint64) *bigInt {
	a := bigNew()
	a.SetUint64(x)
	return a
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

//------------------------------------------------------------------------------

func ProbablyPrimeInt64(n int64) bool {
	bigN := bigNewInt(n)
	return bigN.ProbablyPrime(1)
}

func ProbablyPrimeUint64(n uint64) bool {
	bigN := bigNewUint64(n)
	return bigN.ProbablyPrime(1)
}
