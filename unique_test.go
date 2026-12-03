package main

import (
	"path/filepath"
	"regexp"
	"testing"
)

func TestUniqueValuesDifferByHostButKeepTheirShape(t *testing.T) {
	names := []string{"web01.tyo1", "web02.tyo1"}
	unique := uniquePattern([]string{"serial", "mac_address"})
	day1 := mustWriteFixture(t, fixture{names: names, seed: "s", at: "2026-12-03T00:00:00Z", unique: unique})
	day2 := mustWriteFixture(t, fixture{names: names, seed: "s", at: "2026-12-04T00:00:00Z", unique: unique})

	data := func(out, name string) map[string]any {
		return readRecords(t, filepath.Join(out, name, "hostfacts.jsonl"))[0]["data"].(map[string]any)
	}
	a, b := data(day1, "web01.tyo1"), data(day1, "web02.tyo1")
	if a["serial"] == b["serial"] || a["mac_address"] == b["mac_address"] {
		t.Errorf("web01 %v and web02 %v share a unique value", a, b)
	}
	if !regexp.MustCompile(`^[A-Z]{2}[0-9]{5}$`).MatchString(a["serial"].(string)) ||
		!regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`).MatchString(a["mac_address"].(string)) {
		t.Errorf("web01 = %v, want a serial and a MAC address shaped as the template's", a)
	}
	if again := data(day2, "web01.tyo1"); again["serial"] != a["serial"] {
		t.Errorf("web01's serial changed from %v to %v between days", a["serial"], again["serial"])
	}
	if a["name"] != "R&D Linux" {
		t.Errorf("name = %v, want the template's: it is not in -unique", a["name"])
	}
}
