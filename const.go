package overflow

import (
	"math"
)

// from math
const intSize = 32 << (^uint(0) >> 63) // 32 or 64

const (
	maxUint   = math.MaxUint
	maxUint8  = math.MaxUint8
	maxUint16 = math.MaxUint16
	maxUint32 = math.MaxUint32
	maxUint64 = math.MaxUint64
)

const (
	minInt = math.MinInt
	maxInt = math.MaxInt

	minInt8 = math.MinInt8
	maxInt8 = math.MaxInt8

	minInt16 = math.MinInt16
	maxInt16 = math.MaxInt16

	minInt32 = math.MinInt32
	maxInt32 = math.MaxInt32

	minInt64 = math.MinInt64
	maxInt64 = math.MaxInt64
)
