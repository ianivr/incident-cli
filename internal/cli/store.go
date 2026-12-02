package cli

import "github.com/ianivr/incident-cli/internal/incident"

// Store defines the interface for persisting incidents.
type Store interface {
	Create(inc *incident.Incident) error
	Get(id int) (incident.Incident, error)
	List(filter incident.Filter) ([]incident.Incident, error)
	Close(id int) error
}
