package main

import (
	"slices"
	"testing"
)

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	var names []string
	for _, analyzer := range analyzers() {
		names = append(names, analyzer.Name)
	}
	for _, disabled := range []string{"errcheck", "ST1005", "QF1001"} {
		if slices.Contains(names, disabled) {
			t.Errorf("disabled analyzer %s is selected", disabled)
		}
	}
	for _, enabled := range []string{"SA4006", "S1002", "U1000", "printf", "ineffassign"} {
		if !slices.Contains(names, enabled) {
			t.Errorf("enabled analyzer %s is not selected", enabled)
		}
	}
}
