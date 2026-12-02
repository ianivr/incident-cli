package store

import (
	"errors"
	"path/filepath"
	"slices"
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

func TestClose(t *testing.T) {
	tests := []struct {
		name        string
		seed        int  // incidents created before closing
		closeFirst  bool // close the target once before the call under test
		id          int
		wantErr     error
		checkClosed bool // after the call, Get(id) must report it closed
	}{
		{name: "closes an open incident", seed: 2, id: 2, checkClosed: true},
		{name: "already closed", seed: 1, closeFirst: true, id: 1, wantErr: incident.ErrAlreadyClosed, checkClosed: true},
		{name: "unknown id", seed: 1, id: 5, wantErr: ErrNotFound},
		{name: "empty store", seed: 0, id: 1, wantErr: ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			for range tt.seed {
				if err := s.Create(mustNewIncident(t, "seed")); err != nil {
					t.Fatalf("Create: %v", err)
				}
			}
			if tt.closeFirst {
				if err := s.Close(tt.id); err != nil {
					t.Fatalf("first Close(%d): %v", tt.id, err)
				}
			}

			err := s.Close(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Close(%d) error = %v, want %v", tt.id, err, tt.wantErr)
			}

			if tt.checkClosed {
				got, err := s.Get(tt.id)
				if err != nil {
					t.Fatalf("Get(%d): %v", tt.id, err)
				}
				if got.Status != incident.StatusClosed || got.ClosedAt.IsZero() {
					t.Errorf("after Close, Status = %v, ClosedAt = %v; want closed with a timestamp", got.Status, got.ClosedAt)
				}
			}
		})
	}
}

func TestCloseOnlyAffectsTarget(t *testing.T) {
	s := newTestStore(t)
	for range 3 {
		if err := s.Create(mustNewIncident(t, "seed")); err != nil {
			t.Fatalf("Create: %v", err)
		}
	}

	if err := s.Close(2); err != nil {
		t.Fatalf("Close(2): %v", err)
	}

	for _, id := range []int{1, 3} {
		got, err := s.Get(id)
		if err != nil {
			t.Fatalf("Get(%d): %v", id, err)
		}
		if got.Status != incident.StatusOpen {
			t.Errorf("Get(%d).Status = %v, want %v", id, got.Status, incident.StatusOpen)
		}
	}
}

func TestList(t *testing.T) {
	s := newTestStore(t)
	seed := []struct {
		title    string
		severity incident.Severity
		close    bool
	}{
		{title: "a", severity: incident.SeverityHigh},
		{title: "b", severity: incident.SeverityLow},
		{title: "c", severity: incident.SeverityHigh, close: true},
		{title: "d", severity: incident.SeverityCritical, close: true},
	}
	for _, sd := range seed {
		inc, err := incident.New(sd.title, "", sd.severity)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if err := s.Create(inc); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if sd.close {
			if err := s.Close(inc.ID); err != nil {
				t.Fatalf("Close(%d): %v", inc.ID, err)
			}
		}
	}

	tests := []struct {
		name      string
		filter    incident.Filter
		wantTitle []string
	}{
		{name: "no filter", filter: incident.Filter{}, wantTitle: []string{"a", "b", "c", "d"}},
		{name: "open only", filter: incident.Filter{Status: incident.StatusOpen}, wantTitle: []string{"a", "b"}},
		{name: "closed only", filter: incident.Filter{Status: incident.StatusClosed}, wantTitle: []string{"c", "d"}},
		{name: "high severity", filter: incident.Filter{Severity: incident.SeverityHigh}, wantTitle: []string{"a", "c"}},
		{name: "open and high", filter: incident.Filter{Status: incident.StatusOpen, Severity: incident.SeverityHigh}, wantTitle: []string{"a"}},
		{name: "no matches", filter: incident.Filter{Status: incident.StatusInProgress}, wantTitle: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.List(tt.filter)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			var gotTitle []string
			for _, inc := range got {
				gotTitle = append(gotTitle, inc.Title)
			}
			if !slices.Equal(gotTitle, tt.wantTitle) {
				t.Errorf("List(%+v) titles = %v, want %v", tt.filter, gotTitle, tt.wantTitle)
			}
		})
	}
}

func TestListEmptyStore(t *testing.T) {
	got, err := newTestStore(t).List(incident.Filter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("List on empty store returned %d incidents, want 0", len(got))
	}
}
