package main

import (
	"fmt"
	"math"
	"time"
)

func findSqureLimitUint64(max uint64) {

	var (
		a  = bigNew()
		aa = bigNew()

		maxValue = bigNewUint(max)
	)

	// upperLimit
	{
		start := time.Now()
		for i := int64(0); ; i++ {
			a.SetInt64(i)
			aa.Mul(a, a)
			if bigLess(maxValue, aa) {
				fmt.Println("upperLimit:", a, aa)
				break
			}
		}
		fmt.Println(time.Since(start))
	}
}

func findSqureLimitsInt64(max int64) {

	var (
		a  = bigNew()
		aa = bigNew()

		maxValue = bigNewInt(max)
	)

	// lowerLimit
	{
		start := time.Now()
		for i := int64(0); ; i-- {
			a.SetInt64(i)
			aa.Mul(a, a)
			if bigLess(maxValue, aa) {
				fmt.Println("lowerLimit:", a, aa)
				break
			}
		}
		fmt.Println(time.Since(start))
	}

	// upperLimit
	{
		start := time.Now()
		for i := int64(0); ; i++ {
			a.SetInt64(i)
			aa.Mul(a, a)
			if bigLess(maxValue, aa) {
				fmt.Println("upperLimit:", a, aa)
				break
			}
		}
		fmt.Println(time.Since(start))
	}
}

//------------------------------------------------------------------------------

func FindSqureLimitsInt8() {
	findSqureLimitsInt64(math.MaxInt8)
}

func FindSqureLimitsInt16() {
	findSqureLimitsInt64(math.MaxInt16)
}

func FindSqureLimitsInt32() {
	findSqureLimitsInt64(math.MaxInt32)
}

func FindSqureLimitsInt64() {
	findSqureLimitsInt64(math.MaxInt64)
}

//------------------------------------------------------------------------------

func FindSqureLimitUint8() {
	findSqureLimitUint64(math.MaxUint8)
}

func FindSqureLimitUint16() {
	findSqureLimitUint64(math.MaxUint16)
}

func FindSqureLimitUint32() {
	findSqureLimitUint64(math.MaxUint32)
}

func FindSqureLimitUint64() {
	findSqureLimitUint64(math.MaxUint64)
}

//------------------------------------------------------------------------------

func findLimitsInts() {
	fmt.Println("Int8")
	FindSqureLimitsInt8()

	fmt.Println("Int16")
	FindSqureLimitsInt16()

	fmt.Println("Int32")
	FindSqureLimitsInt32()

	fmt.Println("Int64")
	FindSqureLimitsInt64()
}

func findLimitsUints() {
	fmt.Println("Uint8")
	FindSqureLimitUint8()

	fmt.Println("Uint16")
	FindSqureLimitUint16()

	fmt.Println("Uint32")
	FindSqureLimitUint32()

	fmt.Println("Uint64")
	FindSqureLimitUint64()
}
