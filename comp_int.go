package overflow

import (
	"math/bits"

	overflowAlt "github.com/rwxe/overflow"
)

type compInt struct{}

func (compInt) Abs(a int) (int, bool) {
	switch intSize {
	case 32:
		b, ok := compInt32{}.Abs(int32(a))
		return int(b), ok
	case 64:
		b, ok := compInt64{}.Abs(int64(a))
		return int(b), ok
	default:
		return 0, false
	}
}

func (compInt) Add(a, b int) (int, bool) {
	return overflowAlt.Add(a, b)
}

//------------------------------------------------------------------------------

func (compInt) mul1(a, b int) (int, bool) {
	return overflowAlt.Mul(a, b)
}

func intNegAbs(a int) (negative bool, abs uint) {
	if a < 0 {
		return true, uint(-a)
	}
	return false, uint(a)
}

func (compInt) mul2(a, b int) (int, bool) {

	var (
		nA, xA = intNegAbs(a)
		nB, xB = intNegAbs(b)
	)

	hi, lo := bits.Mul(xA, xB)

	if hi != 0 {
		return 0, false
	}

	neg := nA != nB // result is negative

	const k = bits.UintSize - 1
	if (lo >> k) == 1 { // last bit = 1
		isMin := neg && (lo == (1 << k)) // result is min
		if !(isMin) {
			return 0, false
		}
	}

	r := int(lo)
	if neg {
		r = -r
	}

	return r, true
}

func (v compInt) Mul(a, b int) (int, bool) {
	// return v.mul1(a, b)
	return v.mul2(a, b)
}

//------------------------------------------------------------------------------

func (compInt) Square(a int) (int, bool) {
	switch intSize {
	case 32:
		aa, ok := compInt32{}.Square(int32(a))
		return int(aa), ok
	case 64:
		aa, ok := compInt64{}.Square(int64(a))
		return int(aa), ok
	default:
		return 0, false
	}
}

var Int Computer[int] = compInt{}
