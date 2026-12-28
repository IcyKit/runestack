package game

import (
	"encoding/json"
	"os"
)

func LoadSnapshot(path string) (GameSnapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return GameSnapshot{}, err
	}

	gameSnap, err := DecodeSnapshot(data)
	if err != nil {
		return GameSnapshot{}, err
	}
	if err := gameSnap.Validate(); err != nil {
		return GameSnapshot{}, err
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
		return err
	}
	return os.WriteFile(path, bytes, 0o600)
}
