package random

import (
	"math"

	"github.com/gitchander/overflow/utils/zigzag"
)

//------------------------------------------------------------------------------

func RandUint8Sh(r *Rand) uint8 {
	return uint8(r.Uint64()) >> r.Intn(8)
}

func RandUint16Sh(r *Rand) uint16 {
	return uint16(r.Uint64()) >> r.Intn(16)
}

func RandUint32Sh(r *Rand) uint32 {
	return uint32(r.Uint64()) >> r.Intn(32)
}

func RandUint64Sh(r *Rand) uint64 {
	return uint64(r.Uint64()) >> r.Intn(64)
}

//------------------------------------------------------------------------------

func RandInt8Sh(r *Rand) int8 {
	return zigzag.DecodeInt8(RandUint8Sh(r))
}

func RandInt16Sh(r *Rand) int16 {
	return zigzag.DecodeInt16(RandUint16Sh(r))
}

func RandInt32Sh(r *Rand) int32 {
	return zigzag.DecodeInt32(RandUint32Sh(r))
}

func RandInt64Sh(r *Rand) int64 {
	return zigzag.DecodeInt64(RandUint64Sh(r))
}

//------------------------------------------------------------------------------

func RandInt8Test(r *Rand) int8 {
	if r.Intn(100) < 60 {
		return RandInt8Sh(r)
	} else {
		const d = 20
		if RandBool(r) {
			return int8(math.MinInt8 + r.Intn(d))
		} else {
			return int8(math.MaxInt8 - r.Intn(d))
		}
	}
}

func RandInt16Test(r *Rand) int16 {
	if r.Intn(100) < 60 {
		return RandInt16Sh(r)
	} else {
		const d = 20
		if RandBool(r) {
			return int16(math.MinInt16 + r.Intn(d))
		} else {
			return int16(math.MaxInt16 - r.Intn(d))
		}
	}
}

func RandInt32Test(r *Rand) int32 {
	if r.Intn(100) < 60 {
		return RandInt32Sh(r)
	} else {
		const d = 20
		if RandBool(r) {
			return int32(math.MinInt32 + r.Intn(d))
		} else {
			return int32(math.MaxInt32 - r.Intn(d))
		}
	}
}

func RandInt64Test(r *Rand) int64 {
	if r.Intn(100) < 60 {
		return RandInt64Sh(r)
	} else {
		const d = 20
		if RandBool(r) {
			return int64(math.MinInt64 + r.Intn(d))
		} else {
			return int64(math.MaxInt64 - r.Intn(d))
		}
	}
}

//------------------------------------------------------------------------------
