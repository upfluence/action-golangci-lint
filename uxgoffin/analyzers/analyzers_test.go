package analyzers_test

import (
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/upfluence/action-golangci-lint/uxgoffin/analyzers"
)

func TestAnalyzers(t *testing.T) {
	for _, tt := range []struct {
		name     string
		analyzer *analysis.Analyzer
		pkg      string
	}{
		{
			name:     "multi-line signatures are reported and collapsed",
			analyzer: analyzers.SingleLineFunc,
			pkg:      "singlelinefunc",
		},
		{
			name:     "var blocks are reported and regrouped zero-value first",
			analyzer: analyzers.VarOrder,
			pkg:      "varorder",
		},
		{
			name:     "named fields right after embeds get a blank line",
			analyzer: analyzers.EmbedSpacing,
			pkg:      "embedspacing",
		},
		{
			name:     "if statements cuddled under a statement get a blank line",
			analyzer: analyzers.IfSpacing,
			pkg:      "ifspacing",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), tt.analyzer, tt.pkg)
		})
	}
}
