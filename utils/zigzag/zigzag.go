package zigzag

//------------------------------------------------------------------------------

// int8 <-> uint8

func EncodeInt8(i int8) uint8 {
	u := uint8(i) << 1
	if i < 0 {
		u = ^u
	}
	return u
}

func DecodeInt8(u uint8) int8 {
	i := int8(u >> 1)
	if (u & 1) != 0 {
		i = ^i
	}
	return i
}

//------------------------------------------------------------------------------

// int16 <-> uint16

func EncodeInt16(i int16) uint16 {
	u := uint16(i) << 1
	if i < 0 {
		u = ^u
	}
	return u
}

func DecodeInt16(u uint16) int16 {
	i := int16(u >> 1)
	if (u & 1) != 0 {
		i = ^i
	}
	return i
}

//------------------------------------------------------------------------------

// int32 <-> uint32

func EncodeInt32(i int32) uint32 {
	u := uint32(i) << 1
	if i < 0 {
		u = ^u
	}
	return u
}

func DecodeInt32(u uint32) int32 {
	i := int32(u >> 1)
	if (u & 1) != 0 {
		i = ^i
	}
	return i
}

//------------------------------------------------------------------------------

// int64 <-> uint64

func EncodeInt64(i int64) uint64 {
	u := uint64(i) << 1
	if i < 0 {
		u = ^u
	}
	return u
}

func DecodeInt64(u uint64) int64 {
	i := int64(u >> 1)
	if (u & 1) != 0 {
		i = ^i
	}
	return i
}

//------------------------------------------------------------------------------
