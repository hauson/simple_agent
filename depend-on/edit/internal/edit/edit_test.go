package edit

import (
	"os"
	"path/filepath"
	"testing"
)

func TestQuoteNormalizationPreservesCurlyQuotes(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("He said “hello”.\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, err := Apply(Input{
		FilePath:   p,
		OldString:  "He said \"hello\".\n",
		NewString:  "He said \"bye\".\n",
		ReplaceAll: false,
	}, Options{})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}

	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "He said “bye”.\n" {
		t.Fatalf("unexpected content: %q", string(got))
	}
}

func TestReplaceAllUniqueness(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("x\nx\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if _, err := Apply(Input{
		FilePath:   p,
		OldString:  "x\n",
		NewString:  "y\n",
		ReplaceAll: false,
	}, Options{}); err == nil {
		t.Fatalf("expected error for non-unique match")
	}

	res, err := Apply(Input{
		FilePath:   p,
		OldString:  "x\n",
		NewString:  "y\n",
		ReplaceAll: true,
	}, Options{})
	if err != nil {
		t.Fatalf("apply replace_all: %v", err)
	}
	if res.ReplacedCount != 2 {
		t.Fatalf("replacedCount=%d, want 2", res.ReplacedCount)
	}
}

func TestDeleteAlsoRemovesFollowingNewline(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("foo\nbar\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, err := Apply(Input{
		FilePath:   p,
		OldString:  "foo",
		NewString:  "",
		ReplaceAll: false,
	}, Options{})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}

	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "bar\n" {
		t.Fatalf("unexpected content: %q", string(got))
	}
}

func TestCreateNewFileWithEmptyOldString(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "new.txt")

	_, err := Apply(Input{
		FilePath:   p,
		OldString:  "",
		NewString:  "abc\n",
		ReplaceAll: false,
	}, Options{})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}

	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "abc\n" {
		t.Fatalf("unexpected content: %q", string(got))
	}
}

