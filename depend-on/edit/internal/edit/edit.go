package edit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultMaxFileBytes matches claude-code's 1 GiB guard (stat bytes).
const DefaultMaxFileBytes int64 = 1024 * 1024 * 1024

type Input struct {
	FilePath   string `json:"file_path"`
	OldString  string `json:"old_string"`
	NewString  string `json:"new_string"`
	ReplaceAll bool   `json:"replace_all"`
}

type Options struct {
	MaxFileBytes int64
	DryRun       bool
}

type Result struct {
	FilePath        string `json:"file_path"`
	ReplaceAll      bool   `json:"replace_all"`
	ReplacedCount   int    `json:"replaced_count"`
	ActualOldString string `json:"actual_old_string,omitempty"`
	Message         string `json:"message"`
	DryRun          bool   `json:"dry_run"`
}

func Apply(in Input, opts Options) (Result, error) {
	if opts.MaxFileBytes <= 0 {
		opts.MaxFileBytes = DefaultMaxFileBytes
	}
	if in.OldString == in.NewString {
		return Result{}, errors.New("no changes to make: old_string and new_string are exactly the same")
	}

	content, meta, err := readTextFile(in.FilePath, opts.MaxFileBytes)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Empty old_string on nonexistent file means new file creation — valid.
			if in.OldString != "" {
				return Result{}, fmt.Errorf("file does not exist: %s", in.FilePath)
			}
			updated := normalizeInputNewString(in.FilePath, in.NewString)
			updated = normalizeLineEndingsToLF(updated)
			if !opts.DryRun {
				if err := writeTextFile(in.FilePath, updated, fileMeta{
					encoding:    encodingUTF8,
					lineEndings: lineEndingLF,
					hadUTF16BOM: false,
					mode:        0,
				}); err != nil {
					return Result{}, err
				}
			}
			return successResult(in.FilePath, true, 0, "", opts.DryRun), nil
		}
		return Result{}, err
	}

	// File exists with empty old_string — only valid if file is empty (or whitespace only)
	normalizedOld := normalizeLineEndingsToLF(in.OldString)
	normalizedNew := normalizeLineEndingsToLF(normalizeInputNewString(in.FilePath, in.NewString))

	if normalizedOld == "" {
		if strings.TrimSpace(content) != "" {
			return Result{}, errors.New("cannot create new file - file already exists")
		}
		if !opts.DryRun {
			if err := writeTextFile(in.FilePath, normalizedNew, meta); err != nil {
				return Result{}, err
			}
		}
		return successResult(in.FilePath, true, 0, "", opts.DryRun), nil
	}

	actualOld := findActualString(content, normalizedOld)
	if actualOld == "" {
		return Result{}, fmt.Errorf("string to replace not found in file: %q", in.OldString)
	}

	matches := strings.Count(content, actualOld)
	if matches > 1 && !in.ReplaceAll {
		return Result{}, fmt.Errorf("found %d matches of the string to replace, but replace_all is false", matches)
	}

	actualNew := preserveQuoteStyle(normalizedOld, actualOld, normalizedNew)

	updated, replacedCount, err := applyEditToContent(content, actualOld, actualNew, in.ReplaceAll)
	if err != nil {
		return Result{}, err
	}
	if updated == content {
		return Result{}, errors.New("original and edited file match exactly. failed to apply edit")
	}

	if !opts.DryRun {
		if err := writeTextFile(in.FilePath, updated, meta); err != nil {
			return Result{}, err
		}
	}

	return successResult(in.FilePath, in.ReplaceAll, replacedCount, actualOld, opts.DryRun), nil
}

func successResult(filePath string, replaceAll bool, replacedCount int, actualOld string, dryRun bool) Result {
	modifiedNote := ""
	// In claude-code this note is about UI edits; keep empty here.
	if replaceAll {
		return Result{
			FilePath:        filePath,
			ReplaceAll:      true,
			ReplacedCount:   replacedCount,
			ActualOldString: actualOld,
			DryRun:          dryRun,
			Message:         fmt.Sprintf("The file %s has been updated%s. All occurrences were successfully replaced.", filePath, modifiedNote),
		}
	}
	return Result{
		FilePath:        filePath,
		ReplaceAll:      false,
		ReplacedCount:   replacedCount,
		ActualOldString: actualOld,
		DryRun:          dryRun,
		Message:         fmt.Sprintf("The file %s has been updated successfully%s.", filePath, modifiedNote),
	}
}

func normalizeInputNewString(filePath, newString string) string {
	// Claude-code strips trailing whitespace from each line for non-markdown files.
	isMarkdown := strings.HasSuffix(strings.ToLower(filePath), ".md") || strings.HasSuffix(strings.ToLower(filePath), ".mdx")
	if isMarkdown {
		return newString
	}
	return stripTrailingWhitespace(newString)
}

func applyEditToContent(original, oldString, newString string, replaceAll bool) (string, int, error) {
	search := oldString
	// If deleting a block and it's followed by a newline, remove that newline too.
	if newString == "" && !strings.HasSuffix(oldString, "\n") && strings.Contains(original, oldString+"\n") {
		search = oldString + "\n"
	}

	if replaceAll {
		matches := strings.Count(original, search)
		if matches == 0 {
			return original, 0, errors.New("string not found in file. failed to apply edit")
		}
		return strings.ReplaceAll(original, search, newString), matches, nil
	}

	idx := strings.Index(original, search)
	if idx == -1 {
		return original, 0, errors.New("string not found in file. failed to apply edit")
	}
	return strings.Replace(original, search, newString, 1), 1, nil
}

func ensureParentDir(filePath string) error {
	dir := filepath.Dir(filePath)
	return os.MkdirAll(dir, 0o755)
}

