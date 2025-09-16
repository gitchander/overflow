package overflow

import (
	overflowAlt "github.com/rwxe/overflow"
)

type compUint64 struct{}

func (compUint64) Abs(a uint64) (uint64, bool) {
	return a, true
}

func (compUint64) Add(a, b uint64) (uint64, bool) {
	return overflowAlt.UAdd64(a, b)
}

func (compUint64) Mul(a, b uint64) (uint64, bool) {
	return overflowAlt.UMul64(a, b)
}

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
