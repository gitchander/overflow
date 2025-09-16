package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compInt64 struct{}

func (compInt64) Abs(a int64) (int64, bool) {
	if a == minInt64 {
		return 0, false
	}
	if a < 0 {
		a = -a
	}
	return a, true
}

//------------------------------------------------------------------------------

func (compInt64) add1(a, b int64) (int64, bool) {
	c, ok := overflowAlt.Add64(a, b)
	if ok {
		return c, true
	}
	return 0, false
}

func (compInt64) add2(a, b int64) (int64, bool) {
	const (
		min = minInt64
		max = maxInt64
	)
	if a < 0 {
		if b < (min - a) {
			return 0, false
		}
	}
	if a > 0 {
		if b > (max - a) {
			return 0, false
		}
	}
	return a + b, true
}

func (v compInt64) Add(a, b int64) (int64, bool) {
	// return v.add1(a, b)
	return v.add2(a, b)
}

//------------------------------------------------------------------------------

func (compInt64) Mul(a, b int64) (int64, bool) {
	return overflowAlt.Mul64(a, b)
}

func (compInt64) Square(a int64) (int64, bool) {
	const (
		// (2 ^ 63) = 9223372036854775807 (MaxInt64)
		// (3037000500 ^ 2) = 9223372037000250000
		// 9223372036854775807 < 9223372037000250000

		lowerLimit = -3037000500
		upperLimit = +3037000500
	)
	if (lowerLimit < a) && (a < upperLimit) {
		return a * a, true
	}
	return 0, false
}

var Int64 Computer[int64] = compInt64{}
