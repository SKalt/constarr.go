// Command constarr reports assignments and appends to top-level arrays and to
// slices marked with //constarr:immutable.
package main

import (
	"github.com/skalt/constarr.go"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(constarr.Analyzer)
}
