package write

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type readStateFile struct {
	Version int                       `json:"version"`
	Files   map[string]readStateEntry `json:"files"`
}

type readStateEntry struct {
	TimestampMs   int64 `json:"timestampMs"`
	IsPartialView bool  `json:"isPartialView"`
}

func loadReadState(path string) (readStateFile, error) {
	if path == "" {
		return readStateFile{Version: 1, Files: map[string]readStateEntry{}}, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return readStateFile{Version: 1, Files: map[string]readStateEntry{}}, nil
		}
		return readStateFile{}, err
	}
	if len(b) == 0 {
		return readStateFile{Version: 1, Files: map[string]readStateEntry{}}, nil
	}
	var rs readStateFile
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rs); err != nil {
		return readStateFile{}, fmt.Errorf("parse read-state json: %w", err)
	}
	if rs.Files == nil {
		rs.Files = map[string]readStateEntry{}
	}
	if rs.Version == 0 {
		rs.Version = 1
	}
	return rs, nil
}

func saveReadState(path string, rs readStateFile) error {
	if path == "" {
		return nil
	}
	if rs.Version == 0 {
		rs.Version = 1
	}
	if rs.Files == nil {
		rs.Files = map[string]readStateEntry{}
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	b, err := json.MarshalIndent(rs, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	tmp, err := os.CreateTemp(dir, ".iagent-read-state-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
