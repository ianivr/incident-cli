package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ianivr/incident-cli/internal/incident"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		noFile     bool
		wantNextID int
		wantInc    int
		wantErr    error
		// wantAnyErr is for failures without a sentinel to match (syntax
		// errors, ad-hoc validation messages): any non-nil error passes.
		wantAnyErr bool
	}{
		{
			name:    "invalid severity",
			content: `{"next_id": 2, "incidents": [{"id": 1, "title": "x", "severity": "urgent", "status": "open"}]}`,
			wantErr: incident.ErrInvalidSeverity,
		},
		{
			name:       "file does not exist",
			noFile:     true,
			wantNextID: 1,
		},
		{
			name:       "empty file",
			content:    "",
			wantNextID: 1,
		},
		{
			name:       "empty incident list",
			content:    `{"next_id": 1, "incidents": []}`,
			wantNextID: 1,
		},
		{
			name: "valid file with incidents",
			content: `{"next_id": 3, "incidents": [
				{"id": 1, "title": "DB down", "severity": "critical", "status": "open", "created_at": "2026-11-01T10:00:00Z", "updated_at": "2026-11-01T10:00:00Z"},
				{"id": 2, "title": "Disk full", "severity": "low", "status": "closed", "created_at": "2026-11-02T10:00:00Z", "updated_at": "2026-11-02T11:00:00Z", "closed_at": "2026-11-02T11:00:00Z"}
			]}`,
			wantNextID: 3,
			wantInc:    2,
		},
		{
			name:    "invalid status",
			content: `{"next_id": 2, "incidents": [{"id": 1, "title": "x", "severity": "low", "status": "done"}]}`,
			wantErr: incident.ErrInvalidStatus,
		},
		{
			name:    "missing severity",
			content: `{"next_id": 2, "incidents": [{"id": 1, "title": "x", "status": "open"}]}`,
			wantErr: incident.ErrInvalidSeverity,
		},
		{
			name:    "closed without closed_at",
			content: `{"next_id": 2, "incidents": [{"id": 1, "title": "x", "severity": "low", "status": "closed"}]}`,
			wantErr: incident.ErrInconsistentClosedAt,
		},
		{
			name: "duplicate id",
			content: `{"next_id": 3, "incidents": [
				{"id": 1, "title": "a", "severity": "low", "status": "open"},
				{"id": 1, "title": "b", "severity": "low", "status": "open"}
			]}`,
			wantErr: ErrDuplicateID,
		},
		{
			name:       "zero id",
			content:    `{"next_id": 2, "incidents": [{"id": 0, "title": "x", "severity": "low", "status": "open"}]}`,
			wantAnyErr: true,
		},
		{
			name:       "next_id equal to an id",
			content:    `{"next_id": 1, "incidents": [{"id": 1, "title": "x", "severity": "low", "status": "open"}]}`,
			wantAnyErr: true,
		},
		{
			name:       "next_id zero with no incidents",
			content:    `{"next_id": 0, "incidents": []}`,
			wantAnyErr: true,
		},
		{
			name:       "broken json",
			content:    `{not json`,
			wantAnyErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "incidents.json")

			if !tt.noFile {
				if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
					t.Fatalf("failed to write file = %v", err)
				}
			}

			got, err := load(path)

			if tt.wantAnyErr {
				if err == nil {
					t.Fatalf("load() error = nil, want an error")
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("load() error = %v, want %v", err, tt.wantErr)
			}
			if got.NextID != tt.wantNextID {
				t.Errorf("NextID = %d, want %d", got.NextID, tt.wantNextID)
			}
			if len(got.Incidents) != tt.wantInc {
				t.Errorf("len(Incidents) = %d, want %d", len(got.Incidents), tt.wantInc)
			}
		})
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	open, err := incident.New("DB down", "primary replica unreachable", incident.SeverityCritical)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	open.ID = 1

	closed, err := incident.New("Disk full", "", incident.SeverityLow)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	closed.ID = 2
	if err := closed.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	want := fileData{
		NextID:    3,
		Incidents: []incident.Incident{*open, *closed},
	}
	path := filepath.Join(t.TempDir(), "incidents.json")

	if err := save(path, want); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got.NextID != want.NextID {
		t.Errorf("NextID = %d, want %d", got.NextID, want.NextID)
	}
	if len(got.Incidents) != len(want.Incidents) {
		t.Fatalf("len(Incidents) = %d, want %d", len(got.Incidents), len(want.Incidents))
	}
	for i := range want.Incidents {
		g, w := got.Incidents[i], want.Incidents[i]
		if g.ID != w.ID || g.Title != w.Title || g.Status != w.Status {
			t.Errorf("Incidents[%d] = {ID:%d Title:%q Status:%v}, want {ID:%d Title:%q Status:%v}",
				i, g.ID, g.Title, g.Status, w.ID, w.Title, w.Status)
		}
		if !g.ClosedAt.Equal(w.ClosedAt) {
			t.Errorf("Incidents[%d].ClosedAt = %v, want %v", i, g.ClosedAt, w.ClosedAt)
		}
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file permissions = %o, want 600", perm)
	}
}

func TestSaveEmptyWritesEmptyArray(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")

	if err := save(path, fileData{NextID: 1}); err != nil {
		t.Fatalf("save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	want := "{\n  \"next_id\": 1,\n  \"incidents\": []\n}"
	if string(data) != want {
		t.Errorf("file content = %s, want %s", data, want)
	}
}
