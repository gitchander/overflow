package prime

import (
	"github.com/gitchander/overflow"
)

//------------------------------------------------------------------------------

type primerInt struct{}

func (primerInt) IsPrime(n int) bool {
	return genericIsPrime(overflow.Int, n)
}

func (primerInt) PrimeFactors(n int) (pfs []int) {
	return genericPrimeFactors(overflow.Int, n)
}

var PrimerInt Primer[int] = primerInt{}

//------------------------------------------------------------------------------

type primerInt32 struct{}

func (primerInt32) IsPrime(n int32) bool {
	return genericIsPrime(overflow.Int32, n)
}

func (primerInt32) PrimeFactors(n int32) (pfs []int32) {
	return genericPrimeFactors(overflow.Int32, n)
}

var PrimerInt32 Primer[int32] = primerInt32{}

//------------------------------------------------------------------------------

type primerInt64 struct{}

func (primerInt64) IsPrime(n int64) bool {
	return genericIsPrime(overflow.Int64, n)
}

func (primerInt64) PrimeFactors(n int64) (pfs []int64) {
	return genericPrimeFactors(overflow.Int64, n)
}

var PrimerInt64 Primer[int64] = primerInt64{}

//------------------------------------------------------------------------------

type primerUint64 struct{}

func (primerUint64) IsPrime(n uint64) bool {
	return genericIsPrime(overflow.Uint64, n)
}

func (primerUint64) PrimeFactors(n uint64) (pfs []uint64) {
	return genericPrimeFactors(overflow.Uint64, n)
}

var PrimerUint64 Primer[uint64] = primerUint64{}

//------------------------------------------------------------------------------
