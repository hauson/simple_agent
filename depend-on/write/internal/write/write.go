package write

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Input struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

type Options struct {
	ReadStatePath       string
	AllowUnseenExisting bool
}

type Result struct {
	Type        string `json:"type"` // create|update
	FilePath    string `json:"file_path"`
	BytesWritten int   `json:"bytes_written"`
	Message     string `json:"message"`
}

func Apply(in Input, opts Options) (Result, error) {
	if in.FilePath == "" {
		return Result{}, errors.New("Write: missing required parameter: file_path")
	}
	fullPath := filepath.Clean(in.FilePath)

	// SECURITY: reject UNC-style paths to avoid unintended network auth.
	if strings.HasPrefix(fullPath, `\\`) || strings.HasPrefix(fullPath, `//`) {
		return Result{}, errors.New("Write: UNC paths are not supported")
	}

	st, err := os.Stat(fullPath)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Result{}, fmt.Errorf("Write: stat failed: %w", err)
	}
	if exists && st.IsDir() {
		return Result{}, fmt.Errorf("Write: cannot write directory: %s", fullPath)
	}

	// Enforce read-before-write only when overwriting an existing file.
	rs, err := loadReadState(opts.ReadStatePath)
	if err != nil {
		return Result{}, err
	}
	if exists && !opts.AllowUnseenExisting {
		entry, ok := rs.Files[fullPath]
		if !ok || entry.IsPartialView {
			return Result{}, errors.New("File has not been read yet. Read it first before writing to it.")
		}
		lastWriteTime := floorUnixMilli(st.ModTime())
		if lastWriteTime > entry.TimestampMs {
			return Result{}, errors.New("File has been modified since read, either by the user or by a linter. Read it again before attempting to write it.")
		}
	}

	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return Result{}, fmt.Errorf("Write: failed to create parent directories: %w", err)
	}

	meta := fileMeta{encoding: encodingUTF8, mode: 0o644}
	var originalContentExists bool
	if exists {
		meta, originalContentExists, err = detectFileMeta(fullPath, st)
		if err != nil {
			return Result{}, err
		}
		_ = originalContentExists // kept for future parity with claude-code
	}

	data := encodeContent(in.Content, meta.encoding)
	if err := writeFileAtomic(fullPath, data, meta.mode); err != nil {
		return Result{}, err
	}

	after, err := os.Stat(fullPath)
	if err != nil {
		return Result{}, fmt.Errorf("Write: stat after write failed: %w", err)
	}
	rs.Files[fullPath] = readStateEntry{
		TimestampMs:   floorUnixMilli(after.ModTime()),
		IsPartialView: false,
	}
	if err := saveReadState(opts.ReadStatePath, rs); err != nil {
		return Result{}, err
	}

	opType := "create"
	msg := fmt.Sprintf("File created successfully at: %s", fullPath)
	if exists {
		opType = "update"
		msg = fmt.Sprintf("The file %s has been updated successfully.", fullPath)
	}

	return Result{
		Type:         opType,
		FilePath:     fullPath,
		BytesWritten: len(data),
		Message:      msg,
	}, nil
}

func floorUnixMilli(t time.Time) int64 {
	// Matches claude-code's Math.floor(mtimeMs) semantics.
	return t.UnixMilli()
}

func SeedReadState(filePath string, partial bool, readStatePath string) error {
	if filePath == "" {
		return errors.New("seed read-state: missing file path")
	}
	st, err := os.Stat(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("seed read-state: file not found: %s", filePath)
		}
		return fmt.Errorf("seed read-state: stat failed: %w", err)
	}
	if st.IsDir() {
		return fmt.Errorf("seed read-state: cannot seed directory: %s", filePath)
	}
	rs, err := loadReadState(readStatePath)
	if err != nil {
		return err
	}
	rs.Files[filePath] = readStateEntry{
		TimestampMs:   floorUnixMilli(st.ModTime()),
		IsPartialView: partial,
	}
	return saveReadState(readStatePath, rs)
}

type encodingType int

const (
	encodingUTF8 encodingType = iota
	encodingUTF16LE
)

type fileMeta struct {
	encoding encodingType
	mode     fs.FileMode
}

func detectFileMeta(path string, st os.FileInfo) (fileMeta, bool, error) {
	meta := fileMeta{
		encoding: encodingUTF8,
		mode:     st.Mode(),
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return fileMeta{}, false, fmt.Errorf("Write: read failed: %w", err)
	}
	if len(b) >= 2 && b[0] == 0xff && b[1] == 0xfe {
		meta.encoding = encodingUTF16LE
	}
	return meta, len(b) > 0, nil
}

func encodeContent(content string, enc encodingType) []byte {
	switch enc {
	case encodingUTF16LE:
		return encodeUTF16LEWithBOM(content)
	default:
		return []byte(content)
	}
}
