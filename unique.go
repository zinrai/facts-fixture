package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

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
