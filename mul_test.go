package overflow

import (
	"math/big"
	"testing"

	"github.com/gitchander/overflow/utils/random"
)

func TestMulInt64Samples(t *testing.T) {
	samples := [][2]int64{
		{0, 0},

		{minInt64, 1},
		{minInt64, minInt64},
		{minInt64, 2},
		{minInt64, 3},

		{minInt64, maxInt64},

		{maxInt64, 1},
		{maxInt64, maxInt64},
	}
	for _, sample := range samples {
		var (
			a = sample[0]
			b = sample[1]
		)
		err := testMulInt64(a, b)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestMulInt64Rand(t *testing.T) {
	r := random.NextRand()
	for i := 0; i < 1000; i++ {
		var (
			a = random.RandInt64Test(r)
			b = random.RandInt64Test(r)
		)
		err := testMulInt64(a, b)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func testMulInt64(a, b int64) error {
	comp := Int64
	c1, ok1 := comp.Mul(a, b)

	var (
		bA = big.NewInt(a)
		bB = big.NewInt(b)
		bC = big.NewInt(0)
	)

	bC.Mul(bA, bB)

	c2, ok2 := bigIntToInt64(bC)

	err := checkHaveWant("ok", ok1, ok2)
	if err != nil {
		return err
	}

	return checkHaveWant("value", c1, c2)
}

func bigIntToInt64(b *big.Int) (int64, bool) {
	if b.IsInt64() {
		return b.Int64(), true
	}
	return 0, false
}
