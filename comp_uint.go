package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compUint struct{}

func (compUint) Inverse(a uint) (uint, bool) {
	return 0, false
}

func (compUint) Abs(a uint) (uint, bool) {
	return a, true
}

func (compUint) Add(a, b uint) (uint, bool) {
	return overflowAlt.UAdd(a, b)
}

func (compUint) Mul(a, b uint) (uint, bool) {
	return overflowAlt.UMul(a, b)
}

func (compUint) Square(a uint) (uint, bool) {
	switch intSize {
	case 32:
		aa, ok := compUint32{}.Square(uint32(a))
		return uint(aa), ok
	case 64:
		aa, ok := compUint64{}.Square(uint64(a))
		return uint(aa), ok
	default:
		return 0, false
	}
}

var Uint Computer[uint] = compUint{}
