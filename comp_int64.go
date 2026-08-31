package overflow

import (
	"math/bits"

	overflowAlt "github.com/rwxe/overflow"
)

type compInt64 struct{}

func (compInt64) Inverse(a int64) (int64, bool) {
	if a == minInt64 {
		return 0, false
	}
	return -a, true
}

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

// Mul

func (compInt64) mulLo1(a, b int64) (int64, bool) {
	return overflowAlt.Mul64(a, b)
}

func (compInt64) mulLo2(a, b int64) (int64, bool) {

	var (
		nA, xA = int64NegAbs(a)
		nB, xB = int64NegAbs(b)
	)

	hi, lo := bits.Mul64(xA, xB)

	neg := nA != nB // result is negative

	//------------------------------------------------

	if hi != 0 {
		return 0, false
	}

	const k = 64 - 1
	if (lo >> k) == 1 { // last bit = 1
		isMin := neg && (lo == (1 << k)) // result is min
		if !(isMin) {
			return 0, false
		}
	}

	r := int64(lo)
	if neg {
		r = -r
	}

	return r, true
}

func (compInt64) mulLo3(a, b int64) (int64, bool) {

	var (
		nA, xA = int64NegAbs(a)
		nB, xB = int64NegAbs(b)
	)

	hi, lo := bits.Mul64(xA, xB)

	neg := nA != nB // result is negative

	//------------------------------------------------

	if hi != 0 {
		return 0, false
	}

	const k = 64 - 1
	if (lo >> k) == 1 { // last bit = 1
		if neg && (lo == (1 << k)) { // result is minInt64
			return minInt64, true
		}
		return 0, false
	}

	r := int64(lo)
	if neg {
		r = -r
	}

	return r, true
}

func (v compInt64) mulLo4(a, b int64) (int64, bool) {

	neg, hi, lo := v.MulFull(a, b)

	if hi != 0 {
		return 0, false
	}

	const k = 64 - 1
	if (lo >> k) == 1 { // last bit = 1
		if neg && (lo == (1 << k)) { // result is minInt64
			return minInt64, true
		}
		return 0, false
	}

	r := int64(lo)
	if neg {
		r = -r
	}

	return r, true
}

func (v compInt64) Mul(a, b int64) (int64, bool) {
	// return v.mulLo1(a, b)
	// return v.mulLo2(a, b)
	// return v.mulLo3(a, b)
	return v.mulLo4(a, b)
}

func (compInt64) MulFull(a, b int64) (neg bool, hi, lo uint64) {

	var (
		negA, absA = int64NegAbs(a)
		negB, absB = int64NegAbs(b)
	)

	hi, lo = bits.Mul64(absA, absB)

	neg = (negA != negB)

	return
}

//------------------------------------------------------------------------------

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
var Int64Ext = compInt64{}

//------------------------------------------------------------------------------

// func int64NegAbs(a int64) (neg bool, abs uint64) {
// 	if a < 0 {
// 		return true, uint64(-a)
// 	}
// 	return false, uint64(a)
// }

// neg - negative

func int64NegAbs(a int64) (neg bool, abs uint64) {

	mask := a >> 63

	neg = (mask != 0)
	abs = uint64((a ^ mask) - mask)

	return
}
