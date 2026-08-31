package overflow

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

type Integer = constraints.Integer

// https://en.wikipedia.org/wiki/Additive_inverse

type Computer[T Integer] interface {
	Inverse(a T) (T, bool)
	Abs(a T) (T, bool)
	Add(a, b T) (T, bool)
	Mul(a, b T) (T, bool)
	Square(a T) (T, bool)

	//MulFull(a, b T) (neg bool, hi, lo T)
}

func checkHaveWant[T comparable](name string, have, want T) error {
	if have != want {
		return fmt.Errorf("invalid %s: have %v, want %v", name, have, want)
	}
	return nil
}
