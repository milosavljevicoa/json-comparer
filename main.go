// Command json-comparer is a terminal app for exploring two JSON documents and
// viewing their differences.
package main

import (
	"fmt"
	"os"

	"json-comparer/tui"
)

func main() {
	if err := tui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "json-comparer:", err)
		os.Exit(1)
	}
}
