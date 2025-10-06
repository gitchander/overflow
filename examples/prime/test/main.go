package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"

	"github.com/gitchander/overflow/examples/prime"
)

func main() {
	testPrimeFactorsInt64()
	// testPrimeFactorsUint64()
	// getPrimeFactors()
	// testIsPrime()
	// testProbablyPrime()
}

func testPrime1() {
	primer := prime.PrimerUint64
	a := math.MinInt64
	x := uint64(a)
	fmt.Println(primer.PrimeFactors(x))
}

func testPrimeFactorsInt64() {

	var (
		primer = prime.PrimerInt64

		as = mergeSlices[int64](
			serialInt64s(100),
			makeInt64sIn(math.MaxInt64-30, math.MaxInt64),
			valueToSlice[int64](math.MaxInt64),
		)
	)

	for _, a := range as {
		pfs := primer.PrimeFactors(a)
		if len(pfs) == 1 {
			fmt.Printf("%d: %v\n", a, pfs)
			fmt.Printf("%d is prime\n", a)
		} else {
			fmt.Printf("%d: %v\n", a, pfs)
		}
	}
}

func testPrimeFactorsUint64() {

	var (
		primer = prime.PrimerUint64

		as = mergeSlices[uint64](
			serialUint64s(100),
			makeUint64sIn(math.MaxUint64-100, math.MaxUint64),
			valueToSlice[uint64](math.MaxUint64),
		)
	)

	fmt.Println("primes:")
	for _, a := range as {
		if prime.ProbablyPrimeUint64(a) {
			fmt.Println(a)
		}
	}

	for _, a := range as {
		pfs := primer.PrimeFactors(a)
		if len(pfs) == 1 {
			fmt.Printf("%d: %v\n", a, pfs)
			fmt.Printf("%d is prime\n", a)
		} else {
			fmt.Printf("%d: %v\n", a, pfs)
		}
	}
}

func getPrimeFactors() {
	if len(os.Args) < 2 {
		log.Fatal("There is no number argument")
	}
	a, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var (
		primer = prime.PrimerInt
	)
	pfs := primer.PrimeFactors(a)
	fmt.Println(pfs)
}

func testIsPrime() {
	k := 0
	var (
		primer = prime.PrimerInt
	)
	for i := 0; i < 1000; i++ {
		if primer.IsPrime(i) {
			fmt.Printf("%4d", i)
			k++
			if (k % 10) == 0 {
				fmt.Println()
			}
		}
	}
	fmt.Println()
}

func serialInts(n int) []int {
	as := make([]int, n)
	for i := 0; i < n; i++ {
		as[i] = i
	}
	return as
}

func serialInt64s(n int64) []int64 {
	as := make([]int64, n)
	for i := int64(0); i < n; i++ {
		as[i] = i
	}
	return as
}

func serialUint64s(n uint64) []uint64 {
	as := make([]uint64, n)
	for i := uint64(0); i < n; i++ {
		as[i] = i
	}
	return as
}

func makeIntsIn(min, max int) []int {
	n := max - min
	if n <= 0 {
		return []int{}
	}
	as := make([]int, n)
	for i := 0; i < n; i++ {
		as[i] = min + i
	}
	return as
}

func makeInt64sIn(min, max int64) []int64 {
	n := max - min
	if n <= 0 {
		return []int64{}
	}
	as := make([]int64, n)
	for i := int64(0); i < n; i++ {
		as[i] = min + i
	}
	return as
}

func makeUint64sIn(min, max uint64) []uint64 {
	n := max - min
	if n <= 0 {
		return []uint64{}
	}
	as := make([]uint64, n)
	for i := uint64(0); i < n; i++ {
		as[i] = min + i
	}
	return as
}

// func mergeSlices[T any](a, b []T) []T {
// 	return append(a, b...)
// }

func mergeSlices[T any](as ...[]T) []T {
	var b []T
	for _, a := range as {
		b = append(b, a...)
	}
	return b
}

func valueToSlice[T any](a T) []T {
	return []T{a}
}

func makeSampleInts() []int {
	return mergeSlices(
		serialInts(100),
		makeIntsIn(math.MaxInt-20, math.MaxInt),
		[]int{math.MaxInt},
	)
}

func testProbablyPrime() {

	var n int64

	n = 9223372036854775783 // is prime
	//n = 2 * 3 * 4 * 5 * 7 * 11

	fmt.Println(prime.ProbablyPrimeInt64(n))
}
