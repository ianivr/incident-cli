package store

import (
	"errors"
	"fmt"

	"github.com/ianivr/incident-cli/internal/incident"
)

// JSONStore persists incidents in a single JSON file.
type JSONStore struct {
	path string
}

// NewJSONStore returns a JSONStore that reads and writes the file at path.
// The file does not need to exist yet; it is created on the first write.
func NewJSONStore(path string) *JSONStore {
	return &JSONStore{path: path}
}

// ErrNotFound is returned when an incident with the specified ID does not exist in the store.
var ErrNotFound = errors.New("incident not found")

// Create adds a new incident to the store. It validates the incident, assigns it a unique ID, and saves it to the JSON file.
func (s *JSONStore) Create(inc *incident.Incident) error {
	f, err := load(s.path)
	if err != nil {
		return fmt.Errorf("create incident: %w", err)
	}

	err = inc.Validate()
	if err != nil {
		return fmt.Errorf("create incident: %w", err)
	}

	c := *inc
	c.ID = f.NextID

	f.Incidents = append(f.Incidents, c)
	f.NextID++

	err = save(s.path, f)
	if err != nil {
		return fmt.Errorf("create incident: %w", err)
	}

	inc.ID = c.ID

	return nil
}

// Get retrieves an incident by its ID from the store. If the incident does not exist, it returns ErrNotFound.
func (s *JSONStore) Get(id int) (incident.Incident, error) {
	f, err := load(s.path)
	if err != nil {
		return incident.Incident{}, fmt.Errorf("get incident: %d: %w", id, err)
	}

	for _, inc := range f.Incidents {
		if inc.ID == id {
			return inc, nil
		}
	}

	return incident.Incident{}, fmt.Errorf("get incident: %d: %w", id, ErrNotFound)
}
