package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const template = `{"kind":"os","kind_version":1,"host":"node01","machine_id":"0123456789abcdef0123456789abcdef","generated_at":"2026-12-01T00:00:00Z","producer":"hostfacts","producer_version":"0.1.0","data":{"name":"R&D Linux","serial":"QM00001","mac_address":"52:54:00:34:54:d9","addresses":[{"address":"10.10.0.255"},{"address":"2001:db8:10::1"},{"address":"172.17.0.1"},{"address":"::1"}]}}
{"kind":"dmi","kind_version":1,"host":"node01","machine_id":"0123456789abcdef0123456789abcdef","generated_at":"2026-12-01T00:00:00Z","producer":"hostfacts","producer_version":"0.1.0","per_host":["serial","uuid"],"data":{}}
`

var machineIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func TestEveryHostGetsItsOwnIdentityAndTheTemplatesData(t *testing.T) {
	names := []string{"web01.tyo1", "web02.tyo1", "db01.osk1"}
	out := mustWriteFixture(t, fixture{names: names, seed: "s", at: "2026-12-03T00:00:00Z"})

	seen := map[string]bool{}
	for _, name := range names {
		records := readRecords(t, filepath.Join(out, name, "hostfacts.jsonl"))
		r := records[0]
		if r["host"] != name || r["generated_at"] != "2026-12-03T00:00:00Z" || !machineIDPattern.MatchString(r["machine_id"].(string)) {
			t.Errorf("%s: record = %v, want its own host, machine_id and -at", name, r)
		}
		if records[1]["machine_id"] != r["machine_id"] {
			t.Errorf("%s: lines carry different machine IDs", name)
		}
		if data := r["data"].(map[string]any); data["name"] != "R&D Linux" || data["serial"] != "QM00001" {
			t.Errorf("%s: data = %v, want the template's", name, data)
		}
		seen[r["machine_id"].(string)] = true
	}
	if len(seen) != 3 {
		t.Errorf("machine IDs = %v, want three different", seen)
	}
}

func TestWhatARecordNamesPerHostStaysInEveryHostsRecords(t *testing.T) {
	out := mustWriteFixture(t, fixture{names: []string{"web01.tyo1"}, seed: "s", at: "2026-12-03T00:00:00Z"})

	dmi := readRecords(t, filepath.Join(out, "web01.tyo1", "hostfacts.jsonl"))[1]

	if got, _ := json.Marshal(dmi["per_host"]); string(got) != `["serial","uuid"]` {
		t.Errorf("per_host = %s, want the template's serial and uuid", got)
	}
}

func TestSameSeedGivesTheSameHostsOnEveryDay(t *testing.T) {
	names := []string{"web01.tyo1", "web02.tyo1"}
	day1 := mustWriteFixture(t, fixture{names: names, seed: "s", at: "2026-12-03T00:00:00Z"})
	day2 := mustWriteFixture(t, fixture{names: names, seed: "s", at: "2026-12-04T00:00:00Z"})
	other := mustWriteFixture(t, fixture{names: names, seed: "t", at: "2026-12-03T00:00:00Z"})

	id := func(out string) any {
		return readRecords(t, filepath.Join(out, "web02.tyo1", "hostfacts.jsonl"))[0]["machine_id"]
	}
	if id(day1) != id(day2) {
		t.Errorf("machine ID changed between days: %v, %v", id(day1), id(day2))
	}
	if id(day1) == id(other) {
		t.Errorf("seeds s and t gave the same machine ID %v", id(day1))
	}
}

func mustWriteFixture(t *testing.T, f fixture) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hostfacts.jsonl"), []byte(template), 0o644); err != nil {
		t.Fatal(err)
	}
	templates, err := readTemplates(dir)
	if err != nil {
		t.Fatal(err)
	}
	f.out = filepath.Join(dir, "out")
	if err := writeFixture(templates, f); err != nil {
		t.Fatal(err)
	}
	return f.out
}

// readRecords decodes every line, so that a line that is not JSON fails
// the test.
func readRecords(t *testing.T, path string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		var r map[string]any
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		records = append(records, r)
	}
	return records
}
