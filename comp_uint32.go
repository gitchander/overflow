package overflow

import (
	"math/bits"

	overflowAlt "github.com/rwxe/overflow"
)

type compUint32 struct{}

func (compUint32) Inverse(a uint32) (uint32, bool) {
	return 0, false
}

func (compUint32) Abs(a uint32) (uint32, bool) {
	return a, true
}

//------------------------------------------------------------------------------

// Add

func (compUint32) add1(a, b uint32) (uint32, bool) {
	return overflowAlt.UAdd32(a, b)
}

func (compUint32) add2(a, b uint32) (uint32, bool) {

	sum, carry := bits.Add32(a, b, 0)
	if carry != 0 {
		return 0, false
	}

	return sum, true
}

func (v compUint32) Add(a, b uint32) (uint32, bool) {
	// return v.add1(a, b)
	return v.add2(a, b)
}

//------------------------------------------------------------------------------

// Mul

func (compUint32) mul1(a, b uint32) (uint32, bool) {
	return overflowAlt.UMul32(a, b)
}

func (compUint32) mul2(a, b uint32) (uint32, bool) {

	hi, lo := bits.Mul32(a, b)

	if hi != 0 {
		return 0, false
	}

	return lo, true
}

func (v compUint32) Mul(a, b uint32) (uint32, bool) {
	// return v.mul1(a, b)
	return v.mul2(a, b)
}

//------------------------------------------------------------------------------

func (compUint32) Square(a uint32) (uint32, bool) {
	const (
		upperLimit = 65536
	)
	if a < upperLimit {
		return a * a, true
	}
	return 0, false
}

var Uint32 Computer[uint32] = compUint32{}
