package quicish

import (
	"encoding/binary"
	"io"
)

// MaxVarint is the maximum value that can be encoded as a varint.
const MaxVarint = 1<<62 - 1

// MaxVarintLenN is the maximum number of bytes required to encode an N-bit integer.
const (
	MaxVarintLen8  = 2
	MaxVarintLen16 = 4
	MaxVarintLen32 = 8
	MaxVarintLen64 = 8
)

// AppendUvarint appends the varint-encoded form of v as defined in the QUIC
// specification.
// If v exceeds the maximum encodable value, AppendUvarint will panic.
func AppendUvarint(buf []byte, v uint64) []byte {
	switch {
	case v < 1<<6:
		return append(buf, uint8(v))
	case v < 1<<14:
		return binary.BigEndian.AppendUint16(buf, uint16(v|uint64(0x01)<<14))
	case v < 1<<30:
		return binary.BigEndian.AppendUint32(buf, uint32(v|uint64(0x02)<<30))
	case v < 1<<62:
		return binary.BigEndian.AppendUint64(buf, v|0x03<<62)
	default:
		panic("uint64 exceeds max encodable value")
	}
}

// PutUvarint appends the varint-encoded form of v as defined in the QUIC
// specification.
// If v exceeds the maximum encodable value, or the buffer is too small,
// PutUvarint will panic.
func PutUvarint(buf []byte, v uint64) int {
	switch {
	case v < 1<<6:
		buf[0] = uint8(v)
		return 1
	case v < 1<<14:
		binary.BigEndian.PutUint16(buf, uint16(v|uint64(0x01)<<14))
		return 2
	case v < 1<<30:
		binary.BigEndian.PutUint32(buf, uint32(v|uint64(0x02)<<30))
		return 4
	case v < 1<<62:
		binary.BigEndian.PutUint64(buf, v|uint64(0x03)<<62)
		return 8
	default:
		panic("uint64 exceeds max encodable value")
	}
}

// Uvarint decodes an unsigned integer from buf as defined in the QUIC
// specification.
// It returns the resulting value and the number of bytes read (> 0).
// If buf is too small, the number of bytes read is 0.
func Uvarint(buf []byte) (v uint64, n int) {
	if len(buf) == 0 {
		return 0, 0
	}
	prefix := buf[0] >> 6
	n = 1 << prefix
	if len(buf) < n {
		return 0, 0
	}
	switch n {
	case 1:
		v = uint64(buf[0])
	case 2:
		v = uint64(binary.BigEndian.Uint16(buf)) & ^uint64(0x03<<14)
	case 4:
		v = uint64(binary.BigEndian.Uint32(buf)) & ^uint64(0x03<<30)
	case 8:
		v = binary.BigEndian.Uint64(buf) & ^uint64(0x03<<62)
	}
	return
}

// ReadUvarint reads an unsigned integer encoded as defined in the QUIC
// specification.
// The error is [io.EOF] only if no bytes were read.
// If an [io.EOF] happens after reading some but not all the bytes,
// ReadUvarint returns [io.ErrUnexpectedEOF].
func ReadUvarint(r io.ByteReader) (v uint64, err error) {
	var b byte
	b, err = r.ReadByte()
	if err != nil {
		return 0, err
	}
	prefix := b >> 6
	length := 1 << prefix
	v = uint64(b & 0x3f)
	for i := 1; i < length; i++ {
		b, err = r.ReadByte()
		if err == io.EOF {
			return 0, io.ErrUnexpectedEOF
		}
		if err != nil {
			return 0, err
		}
		v = (v << 8) | uint64(b)
	}
	return v, nil
}
