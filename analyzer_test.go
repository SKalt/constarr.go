package constarr_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/skalt/constarr.go"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), constarr.Analyzer, "a")
}

func TestAnalyzerAcrossPackages(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), constarr.Analyzer, "use")
}

func TestAnalyzerFileWideNolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), constarr.Analyzer, "nolintpkg")
}
