package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// envelope holds a record's properties in the order producers print them,
// each as written, so that only the ones rewritten differ from the template.
type envelope struct {
	Kind            json.RawMessage `json:"kind"`
	KindVersion     json.RawMessage `json:"kind_version"`
	Host            json.RawMessage `json:"host"`
	MachineID       json.RawMessage `json:"machine_id"`
	GeneratedAt     json.RawMessage `json:"generated_at"`
	Producer        json.RawMessage `json:"producer"`
	ProducerVersion json.RawMessage `json:"producer_version"`
	Data            json.RawMessage `json:"data"`
}

type templateFile struct {
	name    string
	records []envelope
}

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

func readTemplates(dir string) ([]templateFile, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s holds no *.jsonl", dir)
	}
	var templates []templateFile
	for _, file := range files {
		t, err := readTemplate(file)
		if err != nil {
			return nil, err
		}
		templates = append(templates, t)
	}
	return templates, nil
}

func readTemplate(file string) (templateFile, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return templateFile{}, err
	}
	t := templateFile{name: filepath.Base(file)}
	for i, line := range bytes.Split(bytes.TrimSuffix(b, []byte("\n")), []byte("\n")) {
		var e envelope
		if err := json.Unmarshal(line, &e); err != nil {
			return templateFile{}, fmt.Errorf("%s line %d: %w", file, i+1, err)
		}
		t.records = append(t.records, e)
	}
	return t, nil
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

// uniquePattern matches the string properties named by keys, at any depth.
// A value with a backslash escape is not matched, and keeps the template's
// value: reshaping the bytes of an escape could leave invalid JSON.
func uniquePattern(keys []string) *regexp.Regexp {
	var quoted []string
	for _, k := range keys {
		quoted = append(quoted, regexp.QuoteMeta(k))
	}
	return regexp.MustCompile(`"(` + strings.Join(quoted, "|") + `)":"([^"\\]*)"`)
}

// uniqueValues gives the host its own value for every property -unique
// names: serials, UUIDs and MAC addresses that every fake host shared would
// make each of them look like the same hardware. The value keeps its shape,
// so a MAC address stays a MAC address.
func uniqueValues(data json.RawMessage, f fixture, h fakeHost) json.RawMessage {
	if f.unique == nil {
		return data
	}
	return f.unique.ReplaceAllFunc(data, func(m []byte) []byte {
		parts := f.unique.FindSubmatch(m)
		key, value := string(parts[1]), string(parts[2])
		return fmt.Appendf(nil, `"%s":"%s"`, key, reshape(value, f.seed+"/"+h.name+"/"+key))
	})
}

// reshape replaces every digit with a digit and every letter with a letter
// of the same case, a hex digit with a hex digit, chosen from salt and the
// value: the same host gets the same value on every run.
func reshape(value, salt string) string {
	stream := sha256.Sum256([]byte(salt + "/" + value))
	out := []byte(value)
	for i, c := range out {
		r := stream[i%len(stream)] + byte(i/len(stream))
		switch {
		case c >= '0' && c <= '9':
			out[i] = '0' + r%10
		case c >= 'a' && c <= 'f':
			out[i] = 'a' + r%6
		case c >= 'A' && c <= 'F':
			out[i] = 'A' + r%6
		case c >= 'a' && c <= 'z':
			out[i] = 'a' + r%26
		case c >= 'A' && c <= 'Z':
			out[i] = 'A' + r%26
		}
	}
	return string(out)
}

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
