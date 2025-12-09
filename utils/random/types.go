package random

type Bit = uint

func RandBit(r *Rand) Bit {
	return Bit(r.Int63() & 1)
}

func RandBool(r *Rand) bool {
	return RandBit(r) == 1
}

func RandBools(r *Rand, bs []bool) {
	d := NewRandomer(r)
	for i := range bs {
		bs[i] = d.Bool()
	}
}

func RandBytes(r *Rand, bs []byte) {
	d := NewRandomer(r)
	d.FillBytes(bs)
}

// pseudorandom number in [min, max) = [min, max-1]

// prev names: [ RandIntByInterval ]
func RandIntIn(r *Rand, min, max int) int {
	return min + r.Intn(max-min)
}
