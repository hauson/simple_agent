package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/cuihaoxin/iagent/write/internal/write"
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

func main() {
	var (
		inMode     = flag.String("input", string(inputFlags), "input mode: flags|json (json reads tool args from stdin)")
		outMode    = flag.String("output", string(outputText), "output mode: text|json")
		readState  = flag.String("read-state", defaultReadStatePath(), "path to read-state JSON (optional but required for overwriting existing files)")
		allowUnseen = flag.Bool("allow-unseen-existing", false, "allow overwriting existing files even if they were not read first (not recommended)")
		seedRead   = flag.Bool("seed-read", false, "seed read-state for a file (used by agent.sh after Read)")
		partial    = flag.Bool("partial", false, "seeded read was partial view (used with -seed-read)")

		filePath = flag.String("file-path", "", "file path to write (absolute or relative)")
		content  = flag.String("content", "", "content to write")
	)
	flag.Parse()

	if *seedRead {
		if *filePath == "" {
			fatalf("missing -file-path for -seed-read")
		}
		abs, err := filepath.Abs(*filePath)
		if err != nil {
			fatalf("abs path: %v", err)
		}
		if err := write.SeedReadState(filepath.Clean(abs), *partial, filepath.Clean(*readState)); err != nil {
			fatalf("%v", err)
		}
		fmt.Print("OK")
		return
	}

	var in write.Input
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
		in = write.Input{
			FilePath: *filePath,
			Content:  *content,
		}
	default:
		fatalf("invalid -input: %q (want flags|json)", *inMode)
	}

	if in.FilePath == "" {
		fatalf("missing file_path")
	}

	abs, err := filepath.Abs(in.FilePath)
	if err != nil {
		fatalf("abs path: %v", err)
	}
	in.FilePath = filepath.Clean(abs)

	opts := write.Options{
		ReadStatePath:         filepath.Clean(*readState),
		AllowUnseenExisting:   *allowUnseen,
	}

	result, err := write.Apply(in, opts)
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

func defaultReadStatePath() string {
	if v := os.Getenv("IAGENT_READ_STATE_FILE"); v != "" {
		return v
	}
	return ""
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "write: "+format+"\n", args...)
	os.Exit(1)
}
