package main

import (
	"math/big"

	"github.com/gitchander/overflow/examples/prime"
)

//------------------------------------------------------------------------------

type bigInt = big.Int

func bigNew() *bigInt {
	return new(bigInt)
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

//------------------------------------------------------------------------------

func ProbablyPrime(n64 int64) bool {
	n := bigNewInt(n64)
	return n.ProbablyPrime(1)
}

//------------------------------------------------------------------------------

type useBig struct{}

func (useBig) IsPrime(k int64) bool {

	var (
		n = bigNewInt(k)

		zero  = bigNewInt(0)
		two   = bigNewInt(2)
		three = bigNewInt(3)

		d  = bigNew()
		dd = bigNew() // dd = d * d

		quo = bigNew()
		rem = bigNew()
	)

	if bigLess(n, two) {
		return false
	}
	if bigEqual(n, two) {
		return true
	}

	bigQuoRem(n, two, quo, rem)
	if bigEqual(rem, zero) {
		return false
	}

	d.Set(three) // d = 3
	for {
		if bigMore(dd.Mul(d, d), n) { // d*d > n
			break
		}

		bigQuoRem(n, d, quo, rem) // quo, rem = (n / d), (n % d)

		if bigEqual(rem, zero) { // (n % d) == 0
			return false
		}

		d.Add(d, two) // d += 2
	}

	return true
}

func (useBig) PrimeFactors(k int64) (pfs []int64) {

	var (
		n = bigNewInt(k)

		zero  = bigNewInt(0)
		two   = bigNewInt(2)
		three = bigNewInt(3)

		d  = bigNew()
		dd = bigNew() // dd = d * d

		quo = bigNew()
		rem = bigNew()
	)

	if bigLess(n, two) { // n < 2
		return []int64{}
	}

	d.Set(two) // d = 2
	for {
		bigQuoRem(n, d, quo, rem) // quo, rem = (n / d), (n % d)

		if bigNotEqual(rem, zero) { // (n % d) != 0
			break
		}

		pfs = append(pfs, d.Int64())

		n.Set(quo) // n /= d
	}

	d.Set(three) // d = 3
	for {
		if bigMore(dd.Mul(d, d), n) { // d*d > n
			break
		}

		for {
			bigQuoRem(n, d, quo, rem) // quo, rem = (n / d), (n % d)

			if bigNotEqual(rem, zero) { // (n % d) != 0
				break
			}

			pfs = append(pfs, d.Int64())

			n.Set(quo) // n /= d
		}

		d.Add(d, two) // d += 2
	}

	if bigMore(n, two) { // n > 2
		pfs = append(pfs, n.Int64())
	}

	return pfs
}

var UseBig prime.Primer[int64] = useBig{}
