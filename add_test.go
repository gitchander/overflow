package overflow

import (
	"testing"

	"github.com/gitchander/overflow/utils/random"
)

//------------------------------------------------------------------------------

func wantAddInt8(a, b int8) (int8, bool) {
	const (
		minValue = minInt8
		maxValue = maxInt8
	)
	c := int16(a) + int16(b)
	if (minValue <= c) && (c <= maxValue) {
		return int8(c), true
	}
	return 0, false
}

func wantAddInt16(a, b int16) (int16, bool) {
	const (
		minValue = minInt16
		maxValue = maxInt16
	)
	c := int32(a) + int32(b)
	if (minValue <= c) && (c <= maxValue) {
		return int16(c), true
	}
	return 0, false
}

func wantAddInt32(a, b int32) (int32, bool) {
	const (
		minValue = minInt32
		maxValue = maxInt32
	)
	c := int64(a) + int64(b)
	if (minValue <= c) && (c <= maxValue) {
		return int32(c), true
	}
	return 0, false
}

//------------------------------------------------------------------------------

func TestAddInt8All(t *testing.T) {
	const (
		minValue = minInt8
		maxValue = maxInt8
	)
	for a := minValue; a <= maxValue; a++ {
		for b := minValue; b <= maxValue; b++ {
			var (
				haveValue, haveOK = Int8.Add(int8(a), int8(b))
				wantValue, wantOK = wantAddInt8(int8(a), int8(b))
			)
			err := checkHaveWant("OK", haveOK, wantOK)
			if err != nil {
				t.Fatal(err)
			}
			err = checkHaveWant("Value", haveValue, wantValue)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

//------------------------------------------------------------------------------

func TestAddInt8(t *testing.T) {
	r := random.NextRand()
	for i := 0; i < 1000; i++ {

		var (
			a = random.RandInt8Test(r)
			b = random.RandInt8Test(r)
		)
		// t.Log(a, b)

		var (
			haveValue, haveOK = Int8.Add(a, b)
			wantValue, wantOK = wantAddInt8(a, b)
		)
		err := checkHaveWant("OK", haveOK, wantOK)
		if err != nil {
			t.Fatal(err)
		}
		err = checkHaveWant("Value", haveValue, wantValue)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestAddInt16(t *testing.T) {
	r := random.NextRand()
	for i := 0; i < 1000; i++ {

		var (
			a = random.RandInt16Test(r)
			b = random.RandInt16Test(r)
		)
		// t.Log(a, b)

		var (
			haveValue, haveOK = Int16.Add(a, b)
			wantValue, wantOK = wantAddInt16(a, b)
		)
		err := checkHaveWant("OK", haveOK, wantOK)
		if err != nil {
			t.Fatal(err)
		}
		err = checkHaveWant("Value", haveValue, wantValue)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestAddInt32(t *testing.T) {
	r := random.NextRand()
	for i := 0; i < 1000; i++ {

		var (
			a = random.RandInt32Test(r)
			b = random.RandInt32Test(r)
		)
		// t.Log(a, b)

		var (
			haveValue, haveOK = Int32.Add(a, b)
			wantValue, wantOK = wantAddInt32(a, b)
		)
		err := checkHaveWant("OK", haveOK, wantOK)
		if err != nil {
			t.Fatal(err)
		}
		err = checkHaveWant("Value", haveValue, wantValue)
		if err != nil {
			t.Fatal(err)
		}
	}
}
