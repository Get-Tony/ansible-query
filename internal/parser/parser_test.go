package parser

import (
	"strings"
	"testing"
)

func TestParse_RootOnly(t *testing.T) {
	in := `@all:
`
	inv, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if inv.Root == nil {
		t.Fatal("root is nil")
	}
	if inv.Root.Name != "all" {
		t.Errorf("root name = %q, want all", inv.Root.Name)
	}
	if !inv.Root.IsGroup {
		t.Error("root should be group")
	}
	if len(inv.Root.Children) != 0 {
		t.Errorf("root children = %d, want 0", len(inv.Root.Children))
	}
}

func TestParse_GroupAndHost(t *testing.T) {
	in := `@all:
  |--@web:
  |  |--web1
`
	inv, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if inv.Root.Name != "all" {
		t.Errorf("root name = %q", inv.Root.Name)
	}
	if len(inv.Root.Children) != 1 {
		t.Fatalf("root children = %d, want 1", len(inv.Root.Children))
	}
	web := inv.Root.Children[0]
	if web.Name != "web" || !web.IsGroup {
		t.Errorf("child = %q isGroup=%v", web.Name, web.IsGroup)
	}
	if len(web.Children) != 1 {
		t.Fatalf("web children = %d, want 1", len(web.Children))
	}
	h := web.Children[0]
	if h.Name != "web1" || h.IsGroup {
		t.Errorf("host = %q isGroup=%v", h.Name, h.IsGroup)
	}
}

func TestParse_HostWithVars(t *testing.T) {
	in := `@all:
  |--@web:
  |  |--web1
  |  |  |--{ansible_host = 10.0.1.1}
  |  |  |--{role = app}
`
	inv, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	web1 := inv.Root.Children[0].Children[0]
	if web1.Vars == nil {
		t.Fatal("host vars nil")
	}
	if v := web1.Vars["ansible_host"]; v != "10.0.1.1" {
		t.Errorf("ansible_host = %q", v)
	}
	if v := web1.Vars["role"]; v != "app" {
		t.Errorf("role = %q", v)
	}
}

func TestParse_SampleGraph(t *testing.T) {
	in := `@all:
  |--@prod_web:
  |  |--prod-web-1
  |  |  |--{ansible_host = 10.0.1.10}
  |  |  |--{env = production}
  |  |--prod-web-2
  |  |  |--{ansible_host = 10.0.1.11}
  |--@monitoring:
  |  |--prod-web-1
  |  |--monitor-1
  |  |  |--{ansible_host = 10.0.2.10}
`
	inv, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if inv.Root.Name != "all" {
		t.Errorf("root = %q", inv.Root.Name)
	}
	groups := inv.Root.Children
	if len(groups) != 2 {
		t.Fatalf("groups = %d", len(groups))
	}
	if groups[0].Name != "prod_web" {
		t.Errorf("first group = %q", groups[0].Name)
	}
	if groups[1].Name != "monitoring" {
		t.Errorf("second group = %q", groups[1].Name)
	}
	// prod_web has prod-web-1, prod-web-2
	pw := groups[0]
	if len(pw.Children) != 2 {
		t.Fatalf("prod_web children = %d", len(pw.Children))
	}
	if pw.Children[0].Name != "prod-web-1" {
		t.Errorf("host = %q", pw.Children[0].Name)
	}
	if pw.Children[0].Vars["ansible_host"] != "10.0.1.10" {
		t.Errorf("ansible_host = %q", pw.Children[0].Vars["ansible_host"])
	}
}

func TestParse_Empty(t *testing.T) {
	_, err := Parse(strings.NewReader(""))
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestParse_EmptyLines(t *testing.T) {
	in := `

@all:

`
	inv, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if inv.Root.Name != "all" {
		t.Errorf("root = %q", inv.Root.Name)
	}
}

func TestParse_Malformed_NoRoot(t *testing.T) {
	in := `  |--@web:
`
	_, err := Parse(strings.NewReader(in))
	if err == nil {
		t.Fatal("expected error when root is not first")
	}
}

func TestParse_Malformed_VarWithoutParent(t *testing.T) {
	in := `  |  |--{x = y}
`
	_, err := Parse(strings.NewReader(in))
	if err == nil {
		t.Fatal("expected error for var without parent")
	}
}

func TestParse_Malformed_UnrecognizedLine(t *testing.T) {
	in := `@all:
  |--garbage!!!
`
	_, err := Parse(strings.NewReader(in))
	if err == nil {
		t.Fatal("expected error for unrecognized line")
	}
}

func TestParse_Malformed_InvalidIndent(t *testing.T) {
	// Skip a depth level - child at depth 2 when we only have root at depth 0
	in := `@all:
  |  |--orphan
`
	_, err := Parse(strings.NewReader(in))
	if err == nil {
		t.Fatal("expected error for invalid indent (depth skip)")
	}
}

func TestParse_RealTestGraph(t *testing.T) {
	in := `@all:
  |--@prod_web:
  |  |--prod-web-1
  |  |  |--{ansible_host = 10.0.1.10}
  |  |  |--{env = production}
  |  |  |--{role = web}
  |  |--prod-web-2
  |  |  |--{ansible_host = 10.0.1.11}
  |  |  |--{env = production}
  |  |  |--{role = web}
  |--@monitoring:
  |  |--prod-web-1
  |  |--monitor-1
  |  |  |--{ansible_host = 10.0.2.10}
  |  |  |--{role = monitoring}
  |--@logging:
  |  |--prod-web-1
  |  |--log-1
  |  |  |--{ansible_host = 10.0.3.10}
`
	inv, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if inv.Root.Name != "all" {
		t.Fatalf("root = %q", inv.Root.Name)
	}
	if len(inv.Root.Children) != 3 {
		t.Fatalf("root children = %d, want 3", len(inv.Root.Children))
	}
	// prod_web has prod-web-1, prod-web-2
	pw := inv.Root.Children[0]
	if pw.Name != "prod_web" {
		t.Fatalf("first group = %q", pw.Name)
	}
	if len(pw.Children) != 2 {
		t.Fatalf("prod_web children = %d", len(pw.Children))
	}
	h1 := pw.Children[0]
	if h1.Name != "prod-web-1" {
		t.Fatalf("host = %q", h1.Name)
	}
	if h1.Vars["ansible_host"] != "10.0.1.10" || h1.Vars["role"] != "web" {
		t.Errorf("vars = %v", h1.Vars)
	}
}

// FuzzParseGraph is the fuzz harness for the parser.
func FuzzParseGraph(f *testing.F) {
	f.Add([]byte(`@all:
  |--@web:
  |  |--web1
  |  |  |--{x = y}
`))
	f.Add([]byte(`@all:
`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<16 {
			return
		}
		_, _ = Parse(strings.NewReader(string(data)))
	})
}
