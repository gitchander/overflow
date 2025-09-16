package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compUint32 struct{}

func (compUint32) Abs(a uint32) (uint32, bool) {
	return a, true
}

func (compUint32) Add(a, b uint32) (uint32, bool) {
	return overflowAlt.UAdd32(a, b)
}

func (compUint32) Mul(a, b uint32) (uint32, bool) {
	return overflowAlt.UMul32(a, b)
}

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
