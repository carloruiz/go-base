package txlint_test

import (
	"testing"

	"github.com/carloruiz/compliance/tools/txlint"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, txlint.Analyzer, "example")
}
