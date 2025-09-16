package overflow

import (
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

func (compInt) Mul(a, b int) (int, bool) {
	return overflowAlt.Mul(a, b)
}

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
