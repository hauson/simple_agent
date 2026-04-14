package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/cuihaoxin/iagent/edit/internal/edit"
)

type outputMode string

const (
	outputText outputMode = "text"
	outputJSON outputMode = "json"
)

type inputMode string

const (
	inputFlags inputMode = "flags"
	inputJSON  inputMode = "json"
)

func main() {
	var (
		inMode       = flag.String("input", string(inputFlags), "input mode: flags|json (json reads tool args from stdin)")
		outMode      = flag.String("output", string(outputText), "output mode: text|json")
		dryRun       = flag.Bool("dry-run", false, "compute edit but do not write to disk")
		maxFileBytes = flag.Int64("max-file-bytes", edit.DefaultMaxFileBytes, "refuse to edit files larger than this many bytes")

		filePath   = flag.String("file-path", "", "file path to modify (absolute or relative)")
		oldString  = flag.String("old-string", "", "text to replace (exact match)")
		newString  = flag.String("new-string", "", "replacement text (must differ from old-string)")
		replaceAll = flag.Bool("replace-all", false, "replace all occurrences (default false)")
	)
	flag.Parse()

	var in edit.Input
	switch inputMode(*inMode) {
	case inputJSON:
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			fatalf("read stdin: %v", err)
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			fatalf("parse json stdin: %v", err)
		}
	case inputFlags:
		in = edit.Input{
			FilePath:   *filePath,
			OldString:  *oldString,
			NewString:  *newString,
			ReplaceAll: *replaceAll,
		}
	default:
		fatalf("invalid -input: %q (want flags|json)", *inMode)
	}

	if in.FilePath == "" {
		fatalf("missing file_path")
	}
	if !filepath.IsAbs(in.FilePath) {
		abs, err := filepath.Abs(in.FilePath)
		if err != nil {
			fatalf("abs path: %v", err)
		}
		in.FilePath = abs
	}
	in.FilePath = filepath.Clean(in.FilePath)

	opts := edit.Options{
		MaxFileBytes: *maxFileBytes,
		DryRun:       *dryRun,
	}

	result, err := edit.Apply(in, opts)
	if err != nil {
		fatalf("%v", err)
	}

	switch outputMode(*outMode) {
	case outputJSON:
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil {
			fatalf("write json: %v", err)
		}
	case outputText:
		fmt.Print(result.Message)
	default:
		fatalf("invalid -output: %q (want text|json)", *outMode)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "edit: "+format+"\n", args...)
	os.Exit(1)
}

