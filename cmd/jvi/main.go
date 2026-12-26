// Command jvi is a terminal app for exploring two JSON documents and
// viewing their differences.
package main

import (
	"fmt"
	"os"

	"github.com/milosavljevicoa/json-vizavi/tui"
)

func main() {
	if err := tui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "jvi:", err)
		os.Exit(1)
	}
}
