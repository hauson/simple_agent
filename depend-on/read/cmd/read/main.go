package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const (
	defaultMaxLines   = 2000
	maxLineChars      = 2000
	maxLinePrefixByte = maxLineChars*4 + 16
)

type inputMode string

const (
	inputFlags inputMode = "flags"
	inputJSON  inputMode = "json"
)

type outputMode string

const (
	outputText outputMode = "text"
	outputJSON outputMode = "json"
)

type toolArgs struct {
	FilePath string      `json:"file_path"`
	Offset   *json.Number `json:"offset,omitempty"`
	Limit    *json.Number `json:"limit,omitempty"`
	Pages    *string     `json:"pages,omitempty"`
}

type readResult struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

func main() {
	var (
		mode       = flag.String("input", string(inputFlags), "input mode: flags|json (json reads tool args from stdin)")
		outMode    = flag.String("output", string(outputText), "output mode: text|json")
		filePath   = flag.String("file-path", "", "file path to read (absolute)")
		offsetFlag = flag.Int("offset", 1, "line number to start reading from (1-indexed)")
		limitFlag  = flag.Int("limit", 0, "number of lines to read (default 2000)")
		pagesFlag  = flag.String("pages", "", "PDF page range (not supported in this tool)")
	)
	flag.Parse()

	args, err := resolveArgs(inputMode(*mode), *filePath, *offsetFlag, *limitFlag, *pagesFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	content, err := runRead(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	switch outputMode(*outMode) {
	case outputText:
		fmt.Print(content)
	case outputJSON:
		b, jerr := json.Marshal(readResult{FilePath: args.FilePath, Content: content})
		if jerr != nil {
			fmt.Fprintln(os.Stderr, jerr.Error())
			os.Exit(1)
		}
		fmt.Print(string(b))
	default:
		fmt.Fprintln(os.Stderr, "invalid -output (expected text|json)")
		os.Exit(2)
	}
}

func resolveArgs(mode inputMode, filePath string, offset, limit int, pages string) (toolArgs, error) {
	switch mode {
	case inputFlags:
		if filePath == "" {
			return toolArgs{}, errors.New("Read: missing required parameter: file_path")
		}
		// Mirror tools.json: absolute path is required.
		if !filepath.IsAbs(filePath) {
			return toolArgs{}, errors.New("Read: file_path must be absolute")
		}
		args := toolArgs{FilePath: filePath}
		if offset >= 0 {
			n := json.Number(fmt.Sprintf("%d", offset))
			args.Offset = &n
		}
		if limit > 0 {
			n := json.Number(fmt.Sprintf("%d", limit))
			args.Limit = &n
		}
		if pages != "" {
			p := pages
			args.Pages = &p
		}
		return args, nil
	case inputJSON:
		dec := json.NewDecoder(os.Stdin)
		dec.UseNumber()
		var args toolArgs
		if err := dec.Decode(&args); err != nil {
			return toolArgs{}, fmt.Errorf("Read: failed to parse stdin JSON: %w", err)
		}
		if args.FilePath == "" {
			return toolArgs{}, errors.New("Read: missing required parameter: file_path")
		}
		if !filepath.IsAbs(args.FilePath) {
			return toolArgs{}, errors.New("Read: file_path must be absolute")
		}
		return args, nil
	default:
		return toolArgs{}, errors.New("invalid -input (expected flags|json)")
	}
}

func runRead(args toolArgs) (string, error) {
	if args.Pages != nil && strings.TrimSpace(*args.Pages) != "" {
		return "", errors.New("Read: pdf pages not supported")
	}

	pathToOpen := args.FilePath
	if isBlockedDevicePath(pathToOpen) {
		return "", fmt.Errorf("Read: cannot read '%s': this device file would block or produce infinite output", args.FilePath)
	}

	// macOS screenshot filenames may contain either regular space or narrow no-break space (U+202F).
	// If the given path doesn't exist, try the alternate.
	if _, err := os.Stat(pathToOpen); err != nil {
		if os.IsNotExist(err) {
			if alt := alternateScreenshotPath(pathToOpen); alt != "" {
				if _, err2 := os.Stat(alt); err2 == nil {
					pathToOpen = alt
				}
			}
		}
	}

	info, err := os.Stat(pathToOpen)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("Read: file not found: %s", args.FilePath)
		}
		return "", fmt.Errorf("Read: stat failed: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("Read: cannot read directory: %s", args.FilePath)
	}
	if info.Size() == 0 {
		return "<system-reminder>Warning: the file exists but the contents are empty.</system-reminder>", nil
	}

	startLine := 1
	if args.Offset != nil {
		if v, ok := numberToInt(*args.Offset); ok {
			startLine = v
		}
	}
	if startLine < 1 {
		startLine = 1
	}

	limit := defaultMaxLines
	if args.Limit != nil {
		if v, ok := numberToInt(*args.Limit); ok && v > 0 {
			limit = v
		}
	}
	if limit < 1 {
		limit = 1
	}

	f, err := os.Open(pathToOpen)
	if err != nil {
		return "", fmt.Errorf("Read: open failed: %w", err)
	}
	defer f.Close()

	r := bufio.NewReaderSize(f, 512*1024)
	stripUTF8BOM(r)

	content, linesEmitted, totalLines, err := readAndFormat(r, startLine, limit)
	if err != nil {
		return "", err
	}
	if linesEmitted == 0 && startLine > 1 && totalLines > 0 {
		return fmt.Sprintf(
			"<system-reminder>Warning: the file exists but is shorter than the provided offset (%d). The file has %d lines.</system-reminder>",
			startLine,
			totalLines,
		), nil
	}
	return content, nil
}

func stripUTF8BOM(r *bufio.Reader) {
	b, err := r.Peek(3)
	if err != nil {
		return
	}
	if len(b) == 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		_, _ = r.Discard(3)
	}
}

func numberToInt(n json.Number) (int, bool) {
	i64, err := n.Int64()
	if err != nil {
		return 0, false
	}
	i := int(i64)
	if int64(i) != i64 {
		return 0, false
	}
	return i, true
}

type lineAccum struct {
	prefix   []byte
	exceeded bool
}

func (a *lineAccum) reset() {
	a.prefix = a.prefix[:0]
	a.exceeded = false
}

func (a *lineAccum) appendSegment(seg []byte) {
	if len(seg) == 0 {
		return
	}
	remaining := maxLinePrefixByte - len(a.prefix)
	if remaining <= 0 {
		a.exceeded = true
		return
	}
	if len(seg) <= remaining {
		a.prefix = append(a.prefix, seg...)
		return
	}
	a.prefix = append(a.prefix, seg[:remaining]...)
	a.exceeded = true
}

func (a *lineAccum) finalize() (string, bool) {
	p := trimToValidUTF8(a.prefix)
	s := string(p)
	truncatedByRunes := false
	if runeCountGreaterThan(s, maxLineChars) {
		s = firstNRunes(s, maxLineChars)
		truncatedByRunes = true
	}
	truncated := a.exceeded || truncatedByRunes
	if truncated {
		s += "…"
	}
	return s, truncated
}

func trimToValidUTF8(b []byte) []byte {
	if utf8.Valid(b) {
		return b
	}
	for i := len(b) - 1; i >= 0; i-- {
		if utf8.Valid(b[:i]) {
			return b[:i]
		}
	}
	return []byte{}
}

func firstNRunes(s string, n int) string {
	if n <= 0 || s == "" {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}

func runeCountGreaterThan(s string, n int) bool {
	if n < 0 {
		return true
	}
	count := 0
	for range s {
		count++
		if count > n {
			return true
		}
	}
	return false
}

func readAndFormat(r *bufio.Reader, startLine, limit int) (string, int, int, error) {
	endLine := startLine + limit - 1

	var (
		out          bytes.Buffer
		lineNo       = 1
		linesEmitted = 0
		totalLines   = 0

		acc       lineAccum
		wantLine  = func(n int) bool { return n >= startLine && n <= endLine }
		prevWasCR = false
		done      = false
	)
	acc.prefix = make([]byte, 0, maxLinePrefixByte)

	emitLine := func() error {
		totalLines = lineNo
		if wantLine(lineNo) {
			lineText, _ := acc.finalize()
			fmt.Fprintf(&out, "%6d\t%s\n", lineNo, lineText)
			linesEmitted++
			if lineNo >= endLine {
				done = true
			}
		}
		acc.reset()
		return nil
	}

	buf := make([]byte, 256*1024)
	for {
		if done {
			break
		}
		n, err := r.Read(buf)
		if n > 0 {
			data := buf[:n]
			if prevWasCR {
				if len(data) > 0 && data[0] == '\n' {
					data = data[1:]
				}
				prevWasCR = false
			}

			for len(data) > 0 && !done {
				idx, delim := indexAnyNewline(data)
				if idx == -1 {
					if wantLine(lineNo) {
						acc.appendSegment(data)
					}
					data = data[:0]
					break
				}

				seg := data[:idx]
				if wantLine(lineNo) {
					acc.appendSegment(seg)
				}

				if err := emitLine(); err != nil {
					return "", 0, 0, err
				}

				lineNo++
				totalLines = lineNo - 1

				data = data[idx+1:]
				if delim == '\r' {
					if len(data) > 0 && data[0] == '\n' {
						data = data[1:]
					} else if len(data) == 0 {
						prevWasCR = true
					}
				}
			}
		}

		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", 0, 0, fmt.Errorf("Read: failed to read file: %w", err)
		}
	}

	if done {
		return trimTrailingNewline(out.String()), linesEmitted, totalLines, nil
	}

	// Final line (no trailing newline).
	if len(acc.prefix) > 0 || acc.exceeded {
		totalLines = lineNo
		if wantLine(lineNo) {
			lineText, _ := acc.finalize()
			fmt.Fprintf(&out, "%6d\t%s\n", lineNo, lineText)
			linesEmitted++
		}
	} else {
		totalLines = lineNo - 1
	}

	return trimTrailingNewline(out.String()), linesEmitted, totalLines, nil
}

func trimTrailingNewline(s string) string {
	return strings.TrimSuffix(s, "\n")
}

func indexAnyNewline(b []byte) (int, byte) {
	nIdx := bytes.IndexByte(b, '\n')
	rIdx := bytes.IndexByte(b, '\r')
	if nIdx == -1 && rIdx == -1 {
		return -1, 0
	}
	if nIdx == -1 {
		return rIdx, '\r'
	}
	if rIdx == -1 {
		return nIdx, '\n'
	}
	if nIdx < rIdx {
		return nIdx, '\n'
	}
	return rIdx, '\r'
}

func isBlockedDevicePath(p string) bool {
	switch p {
	case "/dev/zero", "/dev/random", "/dev/urandom", "/dev/full",
		"/dev/stdin", "/dev/tty", "/dev/console",
		"/dev/stdout", "/dev/stderr",
		"/dev/fd/0", "/dev/fd/1", "/dev/fd/2":
		return true
	}

	// /proc/self/fd/0-2 and /proc/<pid>/fd/0-2 are Linux aliases for stdio.
	if strings.HasPrefix(p, "/proc/") && (strings.HasSuffix(p, "/fd/0") || strings.HasSuffix(p, "/fd/1") || strings.HasSuffix(p, "/fd/2")) {
		return true
	}
	return false
}

func alternateScreenshotPath(filePath string) string {
	filename := filepath.Base(filePath)
	// Match "... <space>AM|PM.png" where the space might be normal or U+202F.
	if !strings.HasSuffix(strings.ToLower(filename), ".png") {
		return ""
	}
	if !strings.Contains(filename, "AM.png") && !strings.Contains(filename, "PM.png") {
		return ""
	}
	if strings.Contains(filename, "\u202FAM.png") {
		return strings.Replace(filePath, "\u202FAM.png", " AM.png", 1)
	}
	if strings.Contains(filename, " AM.png") {
		return strings.Replace(filePath, " AM.png", "\u202FAM.png", 1)
	}
	if strings.Contains(filename, "\u202FPM.png") {
		return strings.Replace(filePath, "\u202FPM.png", " PM.png", 1)
	}
	if strings.Contains(filename, " PM.png") {
		return strings.Replace(filePath, " PM.png", "\u202FPM.png", 1)
	}
	return ""
}
