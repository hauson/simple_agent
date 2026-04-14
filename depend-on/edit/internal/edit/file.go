package edit

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"unicode/utf16"
)

type encodingType int

const (
	encodingUTF8 encodingType = iota
	encodingUTF16LE
)

type lineEndingType int

const (
	lineEndingLF lineEndingType = iota
	lineEndingCRLF
	lineEndingCR
)

type fileMeta struct {
	encoding    encodingType
	lineEndings lineEndingType
	hadUTF16BOM bool
	mode        os.FileMode
}

func readTextFile(path string, maxBytes int64) (string, fileMeta, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", fileMeta{}, err
	}
	if maxBytes > 0 && st.Size() > maxBytes {
		return "", fileMeta{}, fmt.Errorf("file is too large to edit (%d bytes); maximum is %d bytes", st.Size(), maxBytes)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return "", fileMeta{}, err
	}

	meta := fileMeta{
		encoding:    encodingUTF8,
		lineEndings: detectLineEndingsBytes(b),
		hadUTF16BOM: false,
		mode:        st.Mode(),
	}

	// UTF-16LE BOM: 0xFF 0xFE
	if len(b) >= 2 && b[0] == 0xff && b[1] == 0xfe {
		meta.encoding = encodingUTF16LE
		meta.hadUTF16BOM = true
		s, err := decodeUTF16LEWithBOM(b)
		if err != nil {
			return "", fileMeta{}, fmt.Errorf("decode utf16le: %w", err)
		}
		return normalizeLineEndingsToLF(s), meta, nil
	}

	// Assume UTF-8.
	s := string(b)
	return normalizeLineEndingsToLF(s), meta, nil
}

func writeTextFile(path string, contentLF string, meta fileMeta) error {
	if err := ensureParentDir(path); err != nil {
		return err
	}

	content := contentLF
	switch meta.lineEndings {
	case lineEndingCRLF:
		content = strings.ReplaceAll(content, "\n", "\r\n")
	case lineEndingCR:
		content = strings.ReplaceAll(content, "\n", "\r")
	default:
		// LF already
	}

	var out []byte
	switch meta.encoding {
	case encodingUTF16LE:
		out = encodeUTF16LEWithBOM(content)
	default:
		out = []byte(content)
	}

	mode := meta.mode
	if mode == 0 {
		mode = 0o644
	}
	return os.WriteFile(path, out, mode)
}

func detectLineEndingsBytes(b []byte) lineEndingType {
	if bytes.Contains(b, []byte("\r\n")) {
		return lineEndingCRLF
	}
	if bytes.Contains(b, []byte("\r")) && !bytes.Contains(b, []byte("\n")) {
		return lineEndingCR
	}
	return lineEndingLF
}

func normalizeLineEndingsToLF(s string) string {
	// Normalize CRLF then CR.
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s
}

func decodeUTF16LEWithBOM(b []byte) (string, error) {
	if len(b) < 2 || b[0] != 0xff || b[1] != 0xfe {
		return "", fmt.Errorf("missing utf16le BOM")
	}
	payload := b[2:]
	if len(payload)%2 != 0 {
		return "", fmt.Errorf("odd byte length for utf16le payload: %d", len(payload))
	}
	u16 := make([]uint16, 0, len(payload)/2)
	for i := 0; i < len(payload); i += 2 {
		u16 = append(u16, binary.LittleEndian.Uint16(payload[i:i+2]))
	}
	runes := utf16.Decode(u16)
	return string(runes), nil
}

func encodeUTF16LEWithBOM(s string) []byte {
	u16 := utf16.Encode([]rune(s))
	out := make([]byte, 2+len(u16)*2)
	out[0] = 0xff
	out[1] = 0xfe
	for i, v := range u16 {
		binary.LittleEndian.PutUint16(out[2+i*2:2+i*2+2], v)
	}
	return out
}
