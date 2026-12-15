package cli

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ianivr/incident-cli/internal/incident"
)

// fakeStore is an in-memory Store for testing commands without touching disk.
// err, when set, is returned by every method to simulate storage failures.
type fakeStore struct {
	incidents []incident.Incident
	err       error
}

func (f *fakeStore) Create(inc *incident.Incident) error {
	if f.err != nil {
		return f.err
	}
	inc.ID = len(f.incidents) + 1
	f.incidents = append(f.incidents, *inc)
	return nil
}

func (f *fakeStore) Get(id int) (incident.Incident, error) {
	if f.err != nil {
		return incident.Incident{}, f.err
	}
	for _, inc := range f.incidents {
		if inc.ID == id {
			return inc, nil
		}
	}
	return incident.Incident{}, fmt.Errorf("get incident %d: %w", id, errNotFound)
}

func (f *fakeStore) List(filter incident.Filter) ([]incident.Incident, error) {
	if f.err != nil {
		return nil, f.err
	}
	var out []incident.Incident
	for _, inc := range f.incidents {
		if filter.Matches(inc) {
			out = append(out, inc)
		}
	}
	return out, nil
}

func (f *fakeStore) Close(id int) error {
	if f.err != nil {
		return f.err
	}
	for i := range f.incidents {
		if f.incidents[i].ID == id {
			return f.incidents[i].Close()
		}
	}
	return fmt.Errorf("close incident %d: %w", id, errNotFound)
}

var (
	// errNotFound stands in for store.ErrNotFound, which cli must not import.
	errNotFound = errors.New("incident not found")
	// errDisk simulates a storage failure.
	errDisk = errors.New("disk full")
)

// run executes the CLI with args against fs and returns what it printed.
func run(t *testing.T, fs *fakeStore, args ...string) (string, error) {
	t.Helper()
	root := NewRootCmd(func(string) Store { return fs })
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(append(args, "--file", t.TempDir()+"/incidents.json"))
	err := root.Execute()
	return out.String(), err
}

func TestCreateCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		storeErr   error
		wantErr    error
		wantAnyErr bool
		wantOut    string
		wantStored int
	}{
		{
			name:       "creates with required flags",
			args:       []string{"create", "DB down", "--severity", "high"},
			wantOut:    "ID 1",
			wantStored: 1,
		},
		{
			name:       "with description",
			args:       []string{"create", "Disk full", "--severity", "low", "--description", "node-3"},
			wantOut:    "ID 1",
			wantStored: 1,
		},
		{
			name:    "invalid severity",
			args:    []string{"create", "DB down", "--severity", "urgent"},
			wantErr: incident.ErrInvalidSeverity,
		},
		{
			name:    "empty title",
			args:    []string{"create", "", "--severity", "low"},
			wantErr: incident.ErrInvalidTitle,
		},
		{
			name:       "missing severity flag",
			args:       []string{"create", "DB down"},
			wantAnyErr: true,
		},
		{
			name:       "missing title",
			args:       []string{"create", "--severity", "low"},
			wantAnyErr: true,
		},
		{
			name:     "store failure is returned",
			args:     []string{"create", "DB down", "--severity", "high"},
			storeErr: errDisk,
			wantErr:  errDisk,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := &fakeStore{err: tt.storeErr}
			out, err := run(t, fs, tt.args...)

			if tt.wantAnyErr {
				if err == nil {
					t.Fatalf("error = nil, want an error")
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			if !strings.Contains(out, tt.wantOut) {
				t.Errorf("output = %q, want it to contain %q", out, tt.wantOut)
			}
			if len(fs.incidents) != tt.wantStored {
				t.Errorf("stored %d incidents, want %d", len(fs.incidents), tt.wantStored)
			}
		})
	}
}

// seeded returns a fakeStore with one open and one closed incident whose
// timestamps are fixed, so printed output is predictable.
func seeded() *fakeStore {
	created := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	closed := time.Date(2026, 11, 2, 9, 30, 0, 0, time.UTC)
	return &fakeStore{incidents: []incident.Incident{
		{
			ID: 1, Title: "DB down", Description: "primary unreachable",
			Severity: incident.SeverityCritical, Status: incident.StatusOpen,
			CreatedAt: created, UpdatedAt: created,
		},
		{
			ID: 2, Title: "Disk full",
			Severity: incident.SeverityLow, Status: incident.StatusClosed,
			CreatedAt: created, UpdatedAt: closed, ClosedAt: closed,
		},
	}}
}

func TestShowCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantErr    error
		wantAnyErr bool
		wantLines  []string
		dontWant   []string
	}{
		{
			name: "open incident with description",
			args: []string{"show", "1"},
			wantLines: []string{
				"ID: 1", "Title: DB down", "Description: primary unreachable",
				"Severity: critical", "Status: open", "Created At: 2026-11-01 10:00:00",
			},
			dontWant: []string{"Closed At"},
		},
		{
			name:      "closed incident without description",
			args:      []string{"show", "2"},
			wantLines: []string{"Status: closed", "Closed At: 2026-11-02 09:30:00"},
			dontWant:  []string{"Description"},
		},
		{name: "unknown id", args: []string{"show", "9"}, wantErr: errNotFound},
		{name: "non numeric id", args: []string{"show", "abc"}, wantAnyErr: true},
		{name: "missing id", args: []string{"show"}, wantAnyErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := run(t, seeded(), tt.args...)
			if tt.wantAnyErr {
				if err == nil {
					t.Fatalf("error = nil, want an error")
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			for _, line := range tt.wantLines {
				if !strings.Contains(out, line) {
					t.Errorf("output missing %q:\n%s", line, out)
				}
			}
			for _, s := range tt.dontWant {
				if strings.Contains(out, s) {
					t.Errorf("output should not contain %q:\n%s", s, out)
				}
			}
		})
	}
}

func TestCloseCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantErr    error
		wantAnyErr bool
		wantOut    string
	}{
		{name: "closes open incident", args: []string{"close", "1"}, wantOut: "Closed incident with ID 1"},
		{name: "already closed", args: []string{"close", "2"}, wantErr: incident.ErrAlreadyClosed},
		{name: "unknown id", args: []string{"close", "9"}, wantErr: errNotFound},
		{name: "non numeric id", args: []string{"close", "abc"}, wantAnyErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := seeded()
			out, err := run(t, fs, tt.args...)
			if tt.wantAnyErr {
				if err == nil {
					t.Fatalf("error = nil, want an error")
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if !strings.Contains(out, tt.wantOut) {
				t.Errorf("output = %q, want it to contain %q", out, tt.wantOut)
			}
			if got := fs.incidents[0].Status; got != incident.StatusClosed {
				t.Errorf("incident 1 status = %v after close, want %v", got, incident.StatusClosed)
			}
		})
	}
}

func TestListCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantErr    error
		wantIDs    []string // IDs expected as the first column, in order
		wantOut    string   // extra text the output must contain
		storeEmpty bool
		storeErr   error
	}{
		{name: "no filter", args: []string{"list"}, wantIDs: []string{"1", "2"}},
		{name: "by status", args: []string{"list", "--status", "closed"}, wantIDs: []string{"2"}},
		{name: "by severity", args: []string{"list", "--severity", "critical"}, wantIDs: []string{"1"}},
		{name: "both filters", args: []string{"list", "--status", "open", "--severity", "critical"}, wantIDs: []string{"1"}},
		{name: "no matches", args: []string{"list", "--status", "in_progress"}, wantOut: "No incidents found"},
		{name: "empty store", args: []string{"list"}, storeEmpty: true, wantOut: "No incidents found"},
		{name: "invalid status", args: []string{"list", "--status", "bogus"}, wantErr: incident.ErrInvalidStatus},
		{name: "invalid severity", args: []string{"list", "--severity", "bogus"}, wantErr: incident.ErrInvalidSeverity},
		{name: "store failure", args: []string{"list"}, storeErr: errDisk, wantErr: errDisk},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := seeded()
			if tt.storeEmpty {
				fs = &fakeStore{}
			}
			fs.err = tt.storeErr

			out, err := run(t, fs, tt.args...)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			if tt.wantOut != "" && !strings.Contains(out, tt.wantOut) {
				t.Errorf("output missing %q:\n%s", tt.wantOut, out)
			}
			if gotIDs := firstColumn(out); tt.wantIDs != nil && !slices.Equal(gotIDs, tt.wantIDs) {
				t.Errorf("listed IDs = %v, want %v\n%s", gotIDs, tt.wantIDs, out)
			}
		})
	}
}

// TestListAlignsColumns guards against writing around the tabwriter:
// the output must contain no tab characters and every row must start each
// column at the same offset as the header.
func TestListAlignsColumns(t *testing.T) {
	out, err := run(t, seeded(), "list")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if strings.Contains(out, "\t") {
		t.Fatalf("output contains raw tabs, tabwriter was bypassed:\n%s", out)
	}

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	titleCol := strings.Index(lines[0], "TITLE")
	for _, line := range lines[1:] {
		if len(line) <= titleCol || line[titleCol-1] != ' ' || line[titleCol] == ' ' {
			t.Errorf("row not aligned with TITLE column (offset %d):\n%s", titleCol, out)
		}
	}
}

// firstColumn returns the first field of every line after the header.
func firstColumn(out string) []string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var ids []string
	for _, line := range lines[1:] {
		if fields := strings.Fields(line); len(fields) > 0 {
			ids = append(ids, fields[0])
		}
	}
	return ids
}
