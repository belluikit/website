// A command-line tool that lists the messages in a translation catalog,
// reading it exactly as an app loads it.
//
//	go run . translations/de.pxf
package main

import (
	"fmt"
	"os"
	"sort"

	"github.com/belluikit/bellui/lang"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: catalog FILE.pxf")
		os.Exit(2)
	}

	//docs:start read
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	messages, err := lang.ReadCatalog(data)
	if err != nil {
		fmt.Fprintln(os.Stderr, os.Args[1]+":", err)
		os.Exit(1)
	}

	ids := make([]string, 0, len(messages))
	for id := range messages {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		switch m := messages[id].(type) {
		case string:
			fmt.Printf("%s = %q\n", id, m)
		case map[string]any:
			fmt.Printf("%s: a block of %d entries\n", id, len(m))
		}
	}
	//docs:end read
}
