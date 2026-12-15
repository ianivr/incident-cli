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

// load reads the file at path and unmarshals its contents into a fileData struct.
// If the file does not exist, it returns an empty fileData with NextID set to 1.
// It also validates the loaded data.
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

	if err := file.validate(); err != nil {
		return fileData{}, fmt.Errorf("load %s: %w", path, err)
	}

	return file, nil
}

// ErrDuplicateID is returned when an incident ID is duplicated in the file.
var ErrDuplicateID = errors.New("duplicate incident ID")

// validate checks the integrity of the fileData.
// It ensures that all incidents have valid IDs, that NextID is greater than all incident IDs,
// and that there are no duplicate IDs.
func (f fileData) validate() error {
	if f.NextID <= 0 {
		return fmt.Errorf("next_id %d must be a positive integer", f.NextID)
	}

	ids := make(map[int]bool)

	for _, inc := range f.Incidents {
		if err := inc.Validate(); err != nil {
			return fmt.Errorf("incident %d: %w", inc.ID, err)
		}
		if inc.ID <= 0 {
			return fmt.Errorf("incident %d: ID must be positive", inc.ID)
		}
		if f.NextID <= inc.ID {
			return fmt.Errorf("incident %d: NextID %d must be greater than ID", inc.ID, f.NextID)
		}
		if ids[inc.ID] {
			return fmt.Errorf("incident %d: %w", inc.ID, ErrDuplicateID)
		}
		ids[inc.ID] = true
	}

	return nil
}

// save writes the fileData to the specified path in JSON format.
// It ensures that the Incidents slice is not nil, marshals the data with indentation,
// and writes it to the file with appropriate permissions.
func save(path string, f fileData) error {
	if len(f.Incidents) == 0 {
		f.Incidents = []incident.Incident{}
	}

	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}

	if err = os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}

	return nil
}
