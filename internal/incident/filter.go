package incident

// Filter represents a set of criteria to filter incidents.
type Filter struct {
	Status   Status
	Severity Severity
}

// Matches checks if the given incident matches the filter criteria.
func (f Filter) Matches(inc Incident) bool {
	if f.Status != StatusUnknown && inc.Status != f.Status {
		return false
	}
	if f.Severity != SeverityUnknown && inc.Severity != f.Severity {
		return false
	}
	return true
}
