package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compUint16 struct{}

func (compUint16) Inverse(a uint16) (uint16, bool) {
	return 0, false
}

func (compUint16) Abs(a uint16) (uint16, bool) {
	return a, true
}

func (compUint16) Add(a, b uint16) (uint16, bool) {
	return overflowAlt.UAdd16(a, b)
}

func (compUint16) Mul(a, b uint16) (uint16, bool) {
	return overflowAlt.UMul16(a, b)
}

func (compUint16) Square(a uint16) (uint16, bool) {
	const (
		upperLimit = 256
	)
	if a < upperLimit {
		return a * a, true
	}
	return 0, false
}

var Uint16 Computer[uint16] = compUint16{}
