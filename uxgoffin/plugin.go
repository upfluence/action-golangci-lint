package uxgoffin

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/upfluence/action-golangci-lint/uxgoffin/analyzers"
)

func init() {
	register.Plugin("uxgoffin", New)
}

type Plugin struct{}

func New(_ any) (register.LinterPlugin, error) {
	return &Plugin{}, nil
}

func (p *Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{
		analyzers.SingleLineFunc,
		analyzers.VarOrder,
		analyzers.EmbedSpacing,
		analyzers.IfSpacing,
	}, nil
}

func (p *Plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}
