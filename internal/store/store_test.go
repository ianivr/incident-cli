package store

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/ianivr/incident-cli/internal/incident"
)

func newTestStore(t *testing.T) *JSONStore {
	t.Helper()
	return NewJSONStore(filepath.Join(t.TempDir(), "incidents.json"))
}

func mustNewIncident(t *testing.T, title string) *incident.Incident {
	t.Helper()
	inc, err := incident.New(title, "", incident.SeverityHigh)
	if err != nil {
		t.Fatalf("incident.New: %v", err)
	}
	return inc
}

func TestCreateAssignsSequentialIDs(t *testing.T) {
	s := newTestStore(t)

	for want := 1; want <= 3; want++ {
		inc := mustNewIncident(t, "incident")
		if err := s.Create(inc); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if inc.ID != want {
			t.Errorf("after Create #%d, inc.ID = %d, want %d", want, inc.ID, want)
		}
	}
}

func TestCreateThenGet(t *testing.T) {
	s := newTestStore(t)
	inc := mustNewIncident(t, "DB down")
	if err := s.Create(inc); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := s.Get(inc.ID)
	if err != nil {
		t.Fatalf("Get(%d): %v", inc.ID, err)
	}
	if got.ID != inc.ID || got.Title != inc.Title || got.Severity != inc.Severity || got.Status != inc.Status {
		t.Errorf("Get(%d) = %+v, want %+v", inc.ID, got, *inc)
	}
}

func TestCreateInvalidIncident(t *testing.T) {
	s := newTestStore(t)
	inc := &incident.Incident{Severity: incident.SeverityLow, Status: incident.StatusOpen} // no title

	err := s.Create(inc)
	if !errors.Is(err, incident.ErrInvalidTitle) {
		t.Fatalf("Create() error = %v, want %v", err, incident.ErrInvalidTitle)
	}
	if inc.ID != 0 {
		t.Errorf("inc.ID = %d after failed Create, want 0", inc.ID)
	}
	if _, err := s.Get(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(1) error = %v, want %v (nothing should have been saved)", err, ErrNotFound)
	}
}

func TestGetNotFound(t *testing.T) {
	tests := []struct {
		name    string
		seed    int // incidents created before the lookup
		id      int
		wantErr error
	}{
		{name: "empty store", seed: 0, id: 1, wantErr: ErrNotFound},
		{name: "id past the last one", seed: 2, id: 3, wantErr: ErrNotFound},
		{name: "zero id", seed: 2, id: 0, wantErr: ErrNotFound},
		{name: "existing id", seed: 2, id: 2, wantErr: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			for range tt.seed {
				if err := s.Create(mustNewIncident(t, "seed")); err != nil {
					t.Fatalf("Create: %v", err)
				}
			}

			got, err := s.Get(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get(%d) error = %v, want %v", tt.id, err, tt.wantErr)
			}
			if tt.wantErr == nil && got.ID != tt.id {
				t.Errorf("Get(%d).ID = %d", tt.id, got.ID)
			}
		})
	}
}
