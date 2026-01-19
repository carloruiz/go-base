package main

import (
	"github.com/carloruiz/compliance/tools/txlint"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(txlint.Analyzer)
}
