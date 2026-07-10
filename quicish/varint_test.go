package quicish_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/credding/protocol-atoms/quicish"
)

type varintTestCase struct {
	Name  string
	Value uint64
	Buf   []byte
}

func varintTestCases() []varintTestCase {
	return []varintTestCase{
		{Name: "0", Value: 0, Buf: []byte{0}},
		{Name: "1", Value: 1, Buf: []byte{1}},
		{Name: "1<<6-1", Value: 1<<6 - 1, Buf: []byte{0x3f}},
		{Name: "1<<6", Value: 1 << 6, Buf: []byte{0x40, 0x40}},
		{Name: "1<<14-1", Value: 1<<14 - 1, Buf: []byte{0x7f, 0xff}},
		{Name: "1<<14", Value: 1 << 14, Buf: []byte{0x80, 0x00, 0x40, 0x00}},
		{Name: "1<<30-1", Value: 1<<30 - 1, Buf: []byte{0xbf, 0xff, 0xff, 0xff}},
		{Name: "1<<30", Value: 1 << 30, Buf: []byte{0xc0, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x00}},
		{Name: "1<<62-1", Value: 1<<62 - 1, Buf: []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}},
	}
}

func TestAppendUvarint(t *testing.T) {
	for _, tc := range varintTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			buf := make([]byte, 0, 8)
			buf = quicish.AppendUvarint(buf, tc.Value)
			if !bytes.Equal(buf, tc.Buf) {
				t.Errorf("expected [% x], got [% x]", tc.Buf, buf)
			}
		})
	}
	t.Run("1<<62 overflow panic", func(t *testing.T) {
		buf := make([]byte, 0, 8)
		defer func() {
			e := recover()
			if e == nil {
				t.Errorf("expected panic")
			}
		}()
		quicish.AppendUvarint(buf, 1<<62)
	})
}

func TestPutUvarint(t *testing.T) {
	for _, tc := range varintTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			buf := make([]byte, len(tc.Buf))
			n := quicish.PutUvarint(buf, tc.Value)
			if n != len(tc.Buf) {
				t.Errorf("expected %d bytes, got %d", len(tc.Buf), n)
			}
			if !bytes.Equal(buf[:n], tc.Buf) {
				t.Errorf("expected [% x], got [% x]", tc.Buf, buf[:n])
			}
		})
	}
	for _, tc := range varintTestCases() {
		t.Run(tc.Name+" short buf panic", func(t *testing.T) {
			defer func() {
				e := recover()
				if e == nil {
					t.Errorf("expected panic")
				}
			}()
			buf := make([]byte, len(tc.Buf)-1)
			quicish.PutUvarint(buf, tc.Value)
		})
	}
	t.Run("1<<62 overflow panic", func(t *testing.T) {
		buf := make([]byte, 8)
		defer func() {
			e := recover()
			if e == nil {
				t.Errorf("expected panic")
			}
		}()
		quicish.PutUvarint(buf, 1<<62)
	})
}

func TestUvarint(t *testing.T) {
	for _, tc := range varintTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			v, n := quicish.Uvarint(tc.Buf)
			if n != len(tc.Buf) {
				t.Errorf("expected %d bytes, got %d", len(tc.Buf), n)
			}
			if v != tc.Value {
				t.Errorf("expected %d, got %d", tc.Value, v)
			}
		})
	}
	for _, tc := range varintTestCases() {
		t.Run(tc.Name+" short buf", func(t *testing.T) {
			v, n := quicish.Uvarint(tc.Buf[:len(tc.Buf)-1])
			if n != 0 {
				t.Errorf("expected 0 bytes, got %d", n)
			}
			if v != 0 {
				t.Errorf("expected 0, got %d", v)
			}
		})
	}
}

func TestReadUvarint(t *testing.T) {
	for _, tc := range varintTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			v, err := quicish.ReadUvarint(bytes.NewReader(tc.Buf))
			if err != nil {
				t.Errorf("expected nil, got %v", err)
			}
			if v != tc.Value {
				t.Errorf("expected %d, got %d", tc.Value, v)
			}
		})
	}
	for _, tc := range varintTestCases() {
		t.Run(tc.Name+" short buf", func(t *testing.T) {
			var expectedErr error
			if len(tc.Buf) <= 1 {
				expectedErr = io.EOF
			} else {
				expectedErr = io.ErrUnexpectedEOF
			}
			v, err := quicish.ReadUvarint(bytes.NewReader(tc.Buf[:len(tc.Buf)-1]))
			if !errors.Is(err, expectedErr) {
				t.Errorf("expected %v, got %v", expectedErr, err)
			}
			if v != 0 {
				t.Errorf("expected 0, got %d", v)
			}
		})
	}
}
