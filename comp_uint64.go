package overflow

import (
	"math/bits"

	overflowAlt "github.com/rwxe/overflow"
)

type compUint64 struct{}

func (compUint64) Inverse(a uint64) (uint64, bool) {
	return 0, false
}

func (compUint64) Abs(a uint64) (uint64, bool) {
	return a, true
}

//------------------------------------------------------------------------------

// Add

func (compUint64) add1(a, b uint64) (uint64, bool) {
	return overflowAlt.UAdd64(a, b)
}

func (compUint64) add2(a, b uint64) (uint64, bool) {

	sum, carry := bits.Add64(a, b, 0)
	if carry != 0 {
		return 0, false
	}

	return sum, true
}

func (v compUint64) Add(a, b uint64) (uint64, bool) {
	// return v.add1(a, b)
	return v.add2(a, b)
}

//------------------------------------------------------------------------------

// Mul

func (compUint64) mul1(a, b uint64) (uint64, bool) {
	return overflowAlt.UMul64(a, b)
}

func (compUint64) mul2(a, b uint64) (uint64, bool) {

	hi, lo := bits.Mul64(a, b)

	if hi != 0 {
		return 0, false
	}

	return lo, true
}

func (v compUint64) Mul(a, b uint64) (uint64, bool) {
	// return v.mul1(a, b)
	return v.mul2(a, b)
}

func (v compUint64) MulFull(a, b uint64) (hi, lo uint64) {
	hi, lo = bits.Mul64(a, b)
	return
}

//------------------------------------------------------------------------------

func (compUint64) Square(a uint64) (uint64, bool) {
	const (
		upperLimit = 4294967296
	)
	if a < upperLimit {
		return a * a, true
	}
	return 0, false
}

var Uint64 Computer[uint64] = compUint64{}
var Uint64Ext = compUint64{}
