package incident

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestIncidentJSONRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T) *Incident
	}{
		{
			name: "new open incident",
			build: func(t *testing.T) *Incident {
				return mustNew(t, "New Incident", "", SeverityMedium)
			},
		},
		{
			name: "with description and id",
			build: func(t *testing.T) *Incident {
				inc := mustNew(t, "DB down", "primary replica unreachable", SeverityCritical)
				inc.ID = 42
				return inc
			},
		},
		{
			name: "closed incident",
			build: func(t *testing.T) *Incident {
				inc := mustNew(t, "Disk full", "", SeverityLow)
				if err := inc.Close(); err != nil {
					t.Fatalf("Close: %v", err)
				}
				return inc
			},
		},
		{
			name: "in progress incident",
			build: func(t *testing.T) *Incident {
				inc := mustNew(t, "Latency spike", "", SeverityHigh)
				inc.Status = StatusInProgress
				return inc
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertJSONRoundTrip(t, tt.build(t))
		})
	}
}

func mustNew(t *testing.T, title, description string, sev Severity) *Incident {
	t.Helper()
	inc, err := New(title, description, sev)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return inc
}

func assertJSONRoundTrip(t *testing.T, want *Incident) {
	t.Helper()

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var got Incident
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if got.ID != want.ID {
		t.Errorf("ID = %v, want %v", got.ID, want.ID)
	}
	if got.Title != want.Title {
		t.Errorf("Title = %q, want %q", got.Title, want.Title)
	}
	if got.Description != want.Description {
		t.Errorf("Description = %q, want %q", got.Description, want.Description)
	}
	if got.Severity != want.Severity {
		t.Errorf("Severity = %q, want %q", got.Severity, want.Severity)
	}
	if got.Status != want.Status {
		t.Errorf("Status = %q, want %q", got.Status, want.Status)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, want.UpdatedAt)
	}
	if !got.ClosedAt.Equal(want.ClosedAt) {
		t.Errorf("ClosedAt = %v, want %v", got.ClosedAt, want.ClosedAt)
	}
}

func TestValidate(t *testing.T) {
	now := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		modify  func(inc *Incident)
		wantErr error
	}{
		{name: "valid open incident", modify: func(*Incident) {}, wantErr: nil},
		{name: "valid in progress incident", modify: func(inc *Incident) { inc.Status = StatusInProgress }, wantErr: nil},
		{name: "valid closed incident", modify: func(inc *Incident) { inc.Status = StatusClosed; inc.ClosedAt = now }, wantErr: nil},
		{name: "empty title", modify: func(inc *Incident) { inc.Title = "" }, wantErr: ErrInvalidTitle},
		{name: "unknown severity", modify: func(inc *Incident) { inc.Severity = SeverityUnknown }, wantErr: ErrInvalidSeverity},
		{name: "out of range severity", modify: func(inc *Incident) { inc.Severity = Severity(42) }, wantErr: ErrInvalidSeverity},
		{name: "unknown status", modify: func(inc *Incident) { inc.Status = StatusUnknown }, wantErr: ErrInvalidStatus},
		{name: "closed without closed_at", modify: func(inc *Incident) { inc.Status = StatusClosed }, wantErr: ErrInconsistentClosedAt},
		{name: "open with closed_at", modify: func(inc *Incident) { inc.ClosedAt = now }, wantErr: ErrInconsistentClosedAt},
		{name: "in progress with closed_at", modify: func(inc *Incident) { inc.Status = StatusInProgress; inc.ClosedAt = now }, wantErr: ErrInconsistentClosedAt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inc := Incident{
				ID:        1,
				Title:     "DB down",
				Severity:  SeverityHigh,
				Status:    StatusOpen,
				CreatedAt: now,
				UpdatedAt: now,
			}
			tt.modify(&inc)

			if err := inc.Validate(); !errors.Is(err, tt.wantErr) {
				t.Errorf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
