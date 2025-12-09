package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compInt16 struct{}

func (compInt16) Inverse(a int16) (int16, bool) {
	if a == minInt16 {
		return 0, false
	}
	return -a, true
}

func (compInt16) Abs(a int16) (int16, bool) {
	if a == minInt16 {
		return 0, false
	}
	if a < 0 {
		a = -a
	}
	return a, true
}

//------------------------------------------------------------------------------

// Add

func (compInt16) add1(a, b int16) (int16, bool) {
	c, ok := overflowAlt.Add16(a, b)
	if ok {
		return c, true
	}
	return 0, false
}

func (compInt16) add2(a, b int16) (int16, bool) {
	const (
		min = minInt16
		max = maxInt16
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

func (v compInt16) Add(a, b int16) (int16, bool) {
	// return v.add1(a, b)
	return v.add2(a, b)
}

//------------------------------------------------------------------------------

func (compInt16) Mul(a, b int16) (int16, bool) {
	return overflowAlt.Mul16(a, b)
}

func (compInt16) Square(a int16) (int16, bool) {
	const (
		// (2 ^ 15) = 32768 (MaxInt16)
		// (182 ^ 2) = 33124
		// 32768 < 33124

		lowerLimit = -182
		upperLimit = +182
	)
	if (lowerLimit < a) && (a < upperLimit) {
		return a * a, true
	}
	return 0, false
}

var Int16 Computer[int16] = compInt16{}
