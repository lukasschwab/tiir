// Command lint runs Tiir's checks through go vet.
package main

import (
	"strings"

	"github.com/lukasschwab/glint"
	"github.com/lukasschwab/glint/pkg/golangci"
	"golang.org/x/tools/go/analysis"
)

func main() {
	glint.Main(analyzers()...)
}

// analyzers returns the default golangci-lint set without the checks Tiir has
// never enabled: errcheck, plus the ST (style) and QF (quickfix) families.
func analyzers() []*analysis.Analyzer {
	var result []*analysis.Analyzer
	for _, analyzer := range golangci.DefaultAnalyzers() {
		switch name := analyzer.Name; {
		case name == "errcheck":
		case strings.HasPrefix(name, "ST"), strings.HasPrefix(name, "QF"):
		default:
			result = append(result, analyzer)
		}
	}
	return result
}
