package textstream_test

import (
	"bufio"
	"slices"
	"strings"
	"testing"

	"github.com/credding/protocol-atoms/textstream"
	"github.com/stretchr/testify/assert"
)

func TestScanLinesLF(t *testing.T) {
	t.Run("LF", func(t *testing.T) {
		str := "foo\nbar\n"
		scanner := bufio.NewScanner(strings.NewReader(str))
		scanner.Split(textstream.ScanLinesLF)
		lines := slices.Collect(func(yield func(string) bool) {
			for scanner.Scan() {
				yield(scanner.Text())
			}
		})
		assert.Equal(t, []string{"foo", "bar"}, lines)
	})
	t.Run("CRLF", func(t *testing.T) {
		str := "foo\r\nbar\r\n"
		scanner := bufio.NewScanner(strings.NewReader(str))
		scanner.Split(textstream.ScanLinesLF)
		lines := slices.Collect(func(yield func(string) bool) {
			for scanner.Scan() {
				yield(scanner.Text())
			}
		})
		assert.Equal(t, []string{"foo\r", "bar\r"}, lines)
	})
	t.Run("CR with final LF", func(t *testing.T) {
		str := "foo\rbar\r\n"
		scanner := bufio.NewScanner(strings.NewReader(str))
		scanner.Split(textstream.ScanLinesLF)
		lines := slices.Collect(func(yield func(string) bool) {
			for scanner.Scan() {
				yield(scanner.Text())
			}
		})
		assert.Equal(t, []string{"foo\rbar\r"}, lines)
	})
	t.Run("CR", func(t *testing.T) {
		str := "foo\rbar\r"
		scanner := bufio.NewScanner(strings.NewReader(str))
		scanner.Split(textstream.ScanLinesLF)
		lines := slices.Collect(func(yield func(string) bool) {
			for scanner.Scan() {
				yield(scanner.Text())
			}
		})
		assert.Equal(t, []string(nil), lines)
	})
	t.Run("no trailing LF", func(t *testing.T) {
		str := "foo\nbar"
		scanner := bufio.NewScanner(strings.NewReader(str))
		scanner.Split(textstream.ScanLinesLF)
		lines := slices.Collect(func(yield func(string) bool) {
			for scanner.Scan() {
				yield(scanner.Text())
			}
		})
		assert.Equal(t, []string{"foo"}, lines)
	})
}
