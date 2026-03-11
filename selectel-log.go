package selectel_linter

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
)

func init() {
	register.Plugin("selectel_log", New)
}

type Settings struct {
	DisableUpperCase            bool `json:"disable-upper-case"`
	DisableNonEnglish           bool `json:"disable-non-english"`
	DisableSensitiveData        bool `json:"disable-sensitive-data"`
	DisableDefaultSensitiveData bool `json:"disable-default-sensitive-data"`

	CustomSensitiveDataPatterns []string `json:"custom-sensitive-data-patterns"`
}

type Plugin struct {
	settings Settings
}

func New(settings any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	return &Plugin{settings: s}, nil
}

func (f *Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{
		{
			Name: "selectel_log",
			Doc:  "Checks log functions for lowercase english letters without special characters and sensitive data",
			Run:  f.run,
			Requires: []*analysis.Analyzer{
				inspect.Analyzer,
			},
		},
	}, nil
}

func (f *Plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
