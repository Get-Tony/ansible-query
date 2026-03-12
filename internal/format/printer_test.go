package format

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestPrinter_Table(t *testing.T) {
	var buf bytes.Buffer
	pr := NewPrinter(&buf, ModeTable, true)
	pr.Print(&Result{Hosts: []string{"h1", "h2"}})
	out := buf.String()
	if !strings.Contains(out, "h1") || !strings.Contains(out, "h2") {
		t.Errorf("output = %q", out)
	}
}

func TestPrinter_JSON(t *testing.T) {
	var buf bytes.Buffer
	pr := NewPrinter(&buf, ModeJSON, true)
	pr.Print(&Result{Hosts: []string{"h1", "h2"}})
	var m map[string][]string
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(m["hosts"]) != 2 {
		t.Errorf("hosts = %v", m["hosts"])
	}
}
