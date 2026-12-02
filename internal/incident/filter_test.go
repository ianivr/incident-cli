package incident

import "testing"

func TestFilterMatches(t *testing.T) {
	inc := Incident{Status: StatusOpen, Severity: SeverityHigh}

	tests := []struct {
		name   string
		filter Filter
		want   bool
	}{
		{name: "empty filter matches everything", filter: Filter{}, want: true},
		{name: "same status", filter: Filter{Status: StatusOpen}, want: true},
		{name: "different status", filter: Filter{Status: StatusClosed}, want: false},
		{name: "same severity", filter: Filter{Severity: SeverityHigh}, want: true},
		{name: "different severity", filter: Filter{Severity: SeverityLow}, want: false},
		{name: "both match", filter: Filter{Status: StatusOpen, Severity: SeverityHigh}, want: true},
		{name: "status matches, severity does not", filter: Filter{Status: StatusOpen, Severity: SeverityLow}, want: false},
		{name: "severity matches, status does not", filter: Filter{Status: StatusClosed, Severity: SeverityHigh}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filter.Matches(inc); got != tt.want {
				t.Errorf("%+v.Matches(%+v) = %v, want %v", tt.filter, inc, got, tt.want)
			}
		})
	}
}
