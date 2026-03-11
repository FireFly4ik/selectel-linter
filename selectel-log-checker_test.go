package selectel_linter

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzerRule1(t *testing.T) {
	newPlugin, err := register.GetPlugin("selectel_log")
	require.NoError(t, err)

	plugin, err := newPlugin(nil)
	require.NoError(t, err)

	analyzers, err := plugin.BuildAnalyzers()
	require.NoError(t, err)

	analysistest.Run(t, analysistest.TestData(), analyzers[0], "rule1")
}

func TestAnalyzerRule2(t *testing.T) {
	newPlugin, err := register.GetPlugin("selectel_log")
	require.NoError(t, err)

	plugin, err := newPlugin(nil)
	require.NoError(t, err)

	analyzers, err := plugin.BuildAnalyzers()
	require.NoError(t, err)

	analysistest.Run(t, analysistest.TestData(), analyzers[0], "rule2")
}

func TestAnalyzerRule3(t *testing.T) {
	newPlugin, err := register.GetPlugin("selectel_log")
	require.NoError(t, err)

	plugin, err := newPlugin(nil)
	require.NoError(t, err)

	analyzers, err := plugin.BuildAnalyzers()
	require.NoError(t, err)

	analysistest.Run(t, analysistest.TestData(), analyzers[0], "rule3")
}

func TestAnalyzerRule4(t *testing.T) {
	newPlugin, err := register.GetPlugin("selectel_log")
	require.NoError(t, err)

	plugin, err := newPlugin(nil)
	require.NoError(t, err)

	analyzers, err := plugin.BuildAnalyzers()
	require.NoError(t, err)

	analysistest.Run(t, analysistest.TestData(), analyzers[0], "rule4")
}

func TestAnalyzerCombo(t *testing.T) {
	newPlugin, err := register.GetPlugin("selectel_log")
	require.NoError(t, err)

	plugin, err := newPlugin(nil)
	require.NoError(t, err)

	analyzers, err := plugin.BuildAnalyzers()
	require.NoError(t, err)

	analysistest.Run(t, analysistest.TestData(), analyzers[0], "combo")
}
