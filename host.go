package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// fixture is what one run writes: the hosts named, their records as of at,
// and the properties each host gets its own value of.
type fixture struct {
	out    string
	names  []string
	seed   string
	at     string
	unique *regexp.Regexp
}

type fakeHost struct {
	name, machineID string
}

func writeFixture(templates []templateFile, f fixture) error {
	// Must not exist, not merged into: files of an earlier run would be
	// sent as if this run wrote them.
	if err := os.Mkdir(f.out, 0o755); err != nil {
		return err
	}
	for _, name := range f.names {
		if err := writeHost(templates, newFakeHost(f.seed, name), f); err != nil {
			return err
		}
	}
	return nil
}

func writeHost(templates []templateFile, h fakeHost, f fixture) error {
	dir := filepath.Join(f.out, h.name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	for _, t := range templates {
		if err := writeHostFile(filepath.Join(dir, t.name), t, h, f); err != nil {
			return err
		}
	}
	return nil
}

// newFakeHost derives the machine ID from the seed and the name alone, so
// that a host is the same host on every run with that seed.
func newFakeHost(seed, name string) fakeHost {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s/%s", seed, name))
	return fakeHost{name: name, machineID: hex.EncodeToString(sum[:16])}
}

func writeHostFile(path string, t templateFile, h fakeHost, f fixture) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(file)
	enc := json.NewEncoder(w)
	// No HTML escaping: the template's "R&D" stays as it was written.
	enc.SetEscapeHTML(false)
	for _, e := range t.records {
		e.Host = quote(h.name)
		e.MachineID = quote(h.machineID)
		e.GeneratedAt = quote(f.at)
		e.Data = uniqueValues(e.Data, f, h)
		if err := enc.Encode(e); err != nil {
			file.Close()
			return err
		}
	}
	return errors.Join(w.Flush(), file.Close())
}

func quote(s string) json.RawMessage {
	b, _ := json.Marshal(s)
	return b
}
