package random

import (
	"fmt"
	"math/rand"
)

type Rand = rand.Rand

type Randomer struct {
	baseRand *Rand

	bitsAccum word
	bitsCount int
}

func NewRandomer(baseRand *Rand) *Randomer {
	return &Randomer{
		baseRand: baseRand,
	}
}

func (r *Randomer) Rand() *Rand {
	return r.baseRand
}

func (r *Randomer) Uint32() uint32 {
	return r.baseRand.Uint32()
}

func (r *Randomer) Uint64() uint64 {
	return r.baseRand.Uint64()
}

func (r *Randomer) need(n int) {
	if n > bitsPerWord {
		err := fmt.Errorf("more bits are needed than the maximum: need %d, max %d", n, bitsPerWord)
		panic(err)
	}
	if r.bitsCount < n {
		r.bitsAccum = randWord(r.baseRand)
		r.bitsCount = bitsPerWord
	}
}

func (r *Randomer) Bit() Bit {

	n := 1
	r.need(n)

	v := Bit(r.bitsAccum & 1)

	r.bitsAccum >>= n
	r.bitsCount -= n

	return v
}

func (r *Randomer) Bool() bool {
	return r.Bit() == 1
}

func (r *Randomer) Byte() byte {

	n := bitsPerByte
	r.need(n)

	v := byte(r.bitsAccum & 0xff)

	r.bitsAccum >>= n
	r.bitsCount -= n

	return v
}

func (r *Randomer) FillBytes(bs []byte) {

	n := bitsPerByte

	for i := range bs {

		r.need(n)

		bs[i] = byte(r.bitsAccum & 0xff)

		r.bitsAccum >>= n
		r.bitsCount -= n
	}
}

func (r *Randomer) Shuffle(n int, swap func(i, j int)) {

	r.baseRand.Shuffle(n, swap)

	//Shuffle(r.baseRand, n, swap)
}
