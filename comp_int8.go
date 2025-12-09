package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compInt8 struct{}

func (compInt8) Inverse(a int8) (int8, bool) {
	if a == minInt8 {
		return 0, false
	}
	return -a, true
}

func (compInt8) Abs(a int8) (int8, bool) {
	if a == minInt8 {
		return 0, false
	}
	if a < 0 {
		a = -a
	}
	return a, true
}

//------------------------------------------------------------------------------

// Add

func (compInt8) add1(a, b int8) (int8, bool) {
	c, ok := overflowAlt.Add8(a, b)
	if ok {
		return c, true
	}
	return 0, false
}

func (compInt8) add2(a, b int8) (int8, bool) {
	const (
		min = minInt8
		max = maxInt8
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

func (v compInt8) Add(a, b int8) (int8, bool) {
	// return v.add1(a, b)
	return v.add2(a, b)
}

//------------------------------------------------------------------------------

func (compInt8) Mul(a, b int8) (int8, bool) {
	return overflowAlt.Mul8(a, b)
}

func (compInt8) Square(a int8) (int8, bool) {
	const (
		// (2 ^ 7) = 127 (MaxInt8)
		// (12 ^ 2) = 144
		// 127 < 144

		lowerLimit = -12
		upperLimit = +12
	)
	if (lowerLimit < a) && (a < upperLimit) {
		return a * a, true
	}
	return 0, false
}

var Int8 Computer[int8] = compInt8{}
