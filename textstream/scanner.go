package textstream

import "bytes"

// ScanLinesLF is a split function for [bufio.Scanner] that returns each line
// of text, stripped of its trailing end-of-line marker. Lines are terminated
// strictly by the newline character `\n`. The last non-empty line of input
// will be dropped if it has no newline.
func ScanLinesLF(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return i + 1, data[0:i], nil
	}
	if atEOF {
		return len(data), nil, nil
	}
	return 0, nil, nil
}
