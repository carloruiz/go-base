package main

import (
	"github.com/carloruiz/albus/tools/txlint"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(txlint.Analyzer)
}
