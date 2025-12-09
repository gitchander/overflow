package overflow

import (
	"math/bits"

	overflowAlt "github.com/rwxe/overflow"
)

type compInt32 struct{}

func (compInt32) Inverse(a int32) (int32, bool) {
	if a == minInt32 {
		return 0, false
	}
	return -a, true
}

func (compInt32) Abs(a int32) (int32, bool) {
	if a == minInt32 {
		return 0, false
	}
	if a < 0 {
		a = -a
	}
	return a, true
}

//------------------------------------------------------------------------------

func (compInt32) add1(a, b int32) (int32, bool) {
	c, ok := overflowAlt.Add32(a, b)
	if ok {
		return c, true
	}
	return 0, false
}

func (compInt32) add2(a, b int32) (int32, bool) {
	const (
		min = minInt32
		max = maxInt32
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

func (v compInt32) Add(a, b int32) (int32, bool) {
	// return v.add1(a, b)
	return v.add2(a, b)
}

//------------------------------------------------------------------------------

// Mul

func (compInt32) mul1(a, b int32) (int32, bool) {
	return overflowAlt.Mul32(a, b)
}

func int32NegAbs(a int32) (negative bool, abs uint32) {
	if a < 0 {
		return true, uint32(-a)
	}
	return false, uint32(a)
}

func (compInt32) mul2(a, b int32) (int32, bool) {

	var (
		nA, xA = int32NegAbs(a)
		nB, xB = int32NegAbs(b)
	)

	hi, lo := bits.Mul32(xA, xB)

	if hi != 0 {
		return 0, false
	}

	neg := nA != nB // result is negative

	const k = 32 - 1
	if (lo >> k) == 1 { // last bit = 1
		isMin := neg && (lo == (1 << k)) // result is min
		if !(isMin) {
			return 0, false
		}
	}

	r := int32(lo)
	if neg {
		r = -r
	}

	return r, true
}

func (compInt32) mul3(a, b int32) (int32, bool) {

	var (
		nA, xA = int32NegAbs(a)
		nB, xB = int32NegAbs(b)
	)

	hi, lo := bits.Mul32(xA, xB)

	if hi != 0 {
		return 0, false
	}

	neg := nA != nB // result is negative

	const k = 32 - 1
	if (lo >> k) == 1 { // last bit = 1
		if neg && (lo == (1 << k)) { // result is minInt32
			return minInt32, true
		}
		return 0, false
	}

	r := int32(lo)
	if neg {
		r = -r
	}

	return r, true
}

func (v compInt32) Mul(a, b int32) (int32, bool) {
	// return v.mul1(a, b)
	// return v.mul2(a, b)
	return v.mul3(a, b)
}

//------------------------------------------------------------------------------

func (compInt32) Square(a int32) (int32, bool) {
	const (
		// (2 ^ 31) = 2147483647 (MaxInt32)
		// (46341 ^ 2) = 2147488281
		// 2147483647 < 2147488281

		lowerLimit = -46341
		upperLimit = +46341
	)
	if (lowerLimit < a) && (a < upperLimit) {
		return a * a, true
	}
	return 0, false
}

var Int32 Computer[int32] = compInt32{}
