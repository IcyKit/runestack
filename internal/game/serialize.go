package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func LoadSnapshot(path string) (GameSnapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return GameSnapshot{}, fmt.Errorf("reading file: %w", err)
	}

	gameSnap, err := DecodeSnapshot(data)
	if err != nil {
		return GameSnapshot{}, fmt.Errorf("decoding snapshot: %w", err)
	}
	if err := gameSnap.Validate(); err != nil {
		return GameSnapshot{}, fmt.Errorf("validating snapshot: %w", err)
	}
	return gameSnap, nil
}

func EncodeSnapshot(snap GameSnapshot) ([]byte, error) {
	return json.MarshalIndent(snap, "", "  ")
}

func DecodeSnapshot(data []byte) (GameSnapshot, error) {
	var snap GameSnapshot
	err := json.Unmarshal(data, &snap)
	if err != nil {
		return GameSnapshot{}, err
	}
	return snap, nil
}

func (g *Game) Save(path string) error {
	snap := g.Snapshot()
	bytes, err := EncodeSnapshot(snap)
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".runestack-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	defer os.Remove(file.Name())

	if _, err := file.Write(bytes); err != nil {
		_ = file.Close()
		return fmt.Errorf("write temporary file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace save file: %w", err)
	}
	return nil
}
