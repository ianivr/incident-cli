package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/ianivr/incident-cli/internal/incident"
)

type fileData struct {
	NextID    int                 `json:"next_id"`
	Incidents []incident.Incident `json:"incidents"`
}

func load(path string) (fileData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fileData{
				NextID: 1,
			}, nil
		}
		return fileData{}, fmt.Errorf("load incidents: %w", err)
	}

	if len(data) == 0 {
		return fileData{NextID: 1}, nil
	}

	var file fileData
	if err := json.Unmarshal(data, &file); err != nil {
		return fileData{}, fmt.Errorf("unmarshal: %w, %v", err, path)
	}

	return file, nil
}

func save(path string, f fileData) error {
	if len(f.Incidents) == 0 {
		f.Incidents = []incident.Incident{}
	}

	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}

	if err = os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writeFile to %s: %w", path, err)
	}

	return nil
}
