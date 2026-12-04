package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// envelope holds a record's properties in the order producers print them,
// each as written, so that only the ones rewritten differ from the template.
// Every property record.schema.json has is here: one that is not would be
// left out of every fake host's records without a word.
type envelope struct {
	Kind            json.RawMessage `json:"kind"`
	KindVersion     json.RawMessage `json:"kind_version"`
	Host            json.RawMessage `json:"host"`
	MachineID       json.RawMessage `json:"machine_id"`
	GeneratedAt     json.RawMessage `json:"generated_at"`
	Producer        json.RawMessage `json:"producer"`
	ProducerVersion json.RawMessage `json:"producer_version"`
	PerHost         json.RawMessage `json:"per_host,omitempty"`
	Data            json.RawMessage `json:"data"`
}

type templateFile struct {
	name    string
	records []envelope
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
