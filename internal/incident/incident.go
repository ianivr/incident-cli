package incident

import (
	"errors"
	"fmt"
	"time"
)

// Incident represents an incident with its details.
type Incident struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Severity    Severity  `json:"severity"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ClosedAt    time.Time `json:"closed_at,omitzero"`
}

// ErrInvalidTitle is returned when an incident is created with an empty title.
var ErrInvalidTitle = errors.New("title cannot be empty")

// ErrAlreadyClosed is returned when an attempt is made to close an already closed incident.
var ErrAlreadyClosed = errors.New("incident is already closed")

// ErrInconsistentClosedAt is returned when the status and closed_at don't match
var ErrInconsistentClosedAt = errors.New("closed_at does not match status")

// Validate checks if the Incident is valid. Returns nil if it is.
func (inc *Incident) Validate() error {
	if inc.Title == "" {
		return ErrInvalidTitle
	}

	if !inc.Severity.IsValid() {
		return fmt.Errorf("%w: %q", ErrInvalidSeverity, inc.Severity)
	}

	if !inc.Status.IsValid() {
		return fmt.Errorf("%w: %q", ErrInvalidStatus, inc.Status)
	}

	isClosed := inc.Status == StatusClosed
	hasClosedAt := !inc.ClosedAt.IsZero()
	if isClosed != hasClosedAt {
		return fmt.Errorf("%w: %q with %v", ErrInconsistentClosedAt, inc.Status, inc.ClosedAt)
	}

	return nil
}

// New creates a new Incident instance with the provided title, description, and severity. It validates its input and returns an error for invalid incidents.
func New(title, description string, s Severity) (*Incident, error) {
	timeNow := time.Now()

	inc := Incident{
		Title:       title,
		Description: description,
		Severity:    s,
		Status:      StatusOpen,
		CreatedAt:   timeNow,
		UpdatedAt:   timeNow,
	}

	if err := inc.Validate(); err != nil {
		return nil, err
	}

	return &inc, nil
}

// Close marks the incident as closed and records the time of closure. It returns an error if the incident is already closed.
func (inc *Incident) Close() error {
	if inc.Status == StatusClosed {
		return ErrAlreadyClosed
	}

	timeNow := time.Now()

	inc.Status = StatusClosed
	inc.ClosedAt = timeNow
	inc.UpdatedAt = timeNow

	return nil
}
