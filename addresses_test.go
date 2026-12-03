package main

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryHostGetsItsOwnAddressInTheNetworksAndKeepsTheOthers(t *testing.T) {
	names := []string{"web01.tyo1", "web02.tyo1", "web03.tyo1"}
	networks := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("2001:db8::/32")}
	out := mustWriteFixture(t, fixture{names: names, seed: "s", at: "2026-12-03T00:00:00Z", networks: networks})

	want := map[string]string{
		"web01.tyo1": "10.10.0.255 2001:db8:10::1 172.17.0.1 ::1",
		"web02.tyo1": "10.10.1.0 2001:db8:10::2 172.17.0.1 ::1",
		"web03.tyo1": "10.10.1.1 2001:db8:10::3 172.17.0.1 ::1",
	}
	for _, name := range names {
		data := readRecords(t, filepath.Join(out, name, "hostfacts.jsonl"))[0]["data"].(map[string]any)
		var got []string
		for _, a := range data["addresses"].([]any) {
			got = append(got, a.(map[string]any)["address"].(string))
		}
		if strings.Join(got, " ") != want[name] {
			t.Errorf("%s: addresses = %v, want %s", name, got, want[name])
		}
	}
}

func TestRunStopsWhenANetworkHasNoAddressLeftForAHost(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hostfacts.jsonl"), []byte(template), 0o644); err != nil {
		t.Fatal(err)
	}
	templates, err := readTemplates(dir)
	if err != nil {
		t.Fatal(err)
	}

	err = writeFixture(templates, fixture{
		out: filepath.Join(dir, "out"), names: []string{"web01.tyo1", "web02.tyo1"}, seed: "s", at: "2026-12-03T00:00:00Z",
		networks: []netip.Prefix{netip.MustParsePrefix("10.10.0.0/24")},
	})

	if err == nil || !strings.Contains(err.Error(), "web02.tyo1") || !strings.Contains(err.Error(), "10.10.0.0/24") {
		t.Errorf("error = %v, want one that names web02.tyo1 and 10.10.0.0/24", err)
	}
}
