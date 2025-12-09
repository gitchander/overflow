package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compUint8 struct{}

func (compUint8) Inverse(a uint8) (uint8, bool) {
	return 0, false
}

func (compUint8) Abs(a uint8) (uint8, bool) {
	return a, true
}

func (compUint8) Add(a, b uint8) (uint8, bool) {
	return overflowAlt.UAdd8(a, b)
}

func (compUint8) Mul(a, b uint8) (uint8, bool) {
	return overflowAlt.UMul8(a, b)
}

func (compUint8) Square(a uint8) (uint8, bool) {
	const (
		upperLimit = 16
	)
	if a < upperLimit {
		return a * a, true
	}
	return 0, false
}

var Uint8 Computer[uint8] = compUint8{}
