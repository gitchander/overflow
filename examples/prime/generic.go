package prime

import (
	"golang.org/x/exp/constraints"

	"github.com/gitchander/overflow"
)

type Integer = constraints.Integer

type Primer[T Integer] interface {
	IsPrime(n T) bool
	PrimeFactors(n T) (pfs []T)
}

func genericIsPrime[T Integer](computer overflow.Computer[T], n T) bool {

	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if (n % 2) == 0 {
		return false
	}

	for d := T(3); ; d += 2 {

		dd, ok := computer.Square(d)
		if !(ok && (dd <= n)) {
			break
		}

		if (n % d) == 0 {
			return false
		}
	}

	return true
}

func genericPrimeFactors[T Integer](computer overflow.Computer[T], n T) (pfs []T) {

	if n < 2 {
		return []T{}
	}

	for d := T(2); (n % d) == 0; {
		pfs = append(pfs, d)
		n /= d
	}

	for d := T(3); ; d += 2 {

		dd, ok := computer.Square(d)
		if !(ok && (dd <= n)) {
			break
		}

		for (n % d) == 0 {
			pfs = append(pfs, d)
			n /= d
		}
	}

	if n > 2 {
		pfs = append(pfs, n)
	}

	return pfs
}
