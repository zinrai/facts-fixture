package main

import (
	"fmt"
	"os"
	"strings"
)

// readNames reads one host name a line. A name becomes a directory, so it
// may not hold a slash, and two hosts may not share one.
func readNames(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var names []string
	seen := map[string]bool{}
	for i, name := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		name = strings.TrimSpace(name)
		if name == "" || strings.ContainsAny(name, "/\\") || name == "." || name == ".." || seen[name] {
			return nil, fmt.Errorf("%s line %d: %q is empty, not a file name, or repeated", path, i+1, name)
		}
		seen[name] = true
		names = append(names, name)
	}
	return names, nil
}
