package inventory

import (
	"testing"
)

func TestBuildIndex(t *testing.T) {
	inv := &Inventory{
		Root: &Node{Name: "all", IsGroup: true, Children: []*Node{
			{Name: "prod_web", IsGroup: true, Children: []*Node{
				{Name: "prod-web-1", IsGroup: false, Vars: map[string]string{"ansible_host": "10.0.1.10"}},
				{Name: "prod-web-2", IsGroup: false},
			}},
			{Name: "monitoring", IsGroup: true, Children: []*Node{
				{Name: "prod-web-1", IsGroup: false},
				{Name: "monitor-1", IsGroup: false},
			}},
		}},
	}
	idx := BuildIndex(inv)
	if len(idx.GroupToHosts["prod_web"]) != 2 {
		t.Errorf("prod_web hosts = %v", idx.GroupToHosts["prod_web"])
	}
	if len(idx.GroupToHosts["monitoring"]) != 2 {
		t.Errorf("monitoring hosts = %v", idx.GroupToHosts["monitoring"])
	}
	if len(idx.HostToGroups["prod-web-1"]) != 3 {
		t.Errorf("prod-web-1 groups = %v, want 3", idx.HostToGroups["prod-web-1"])
	}
	if v := idx.HostVars["prod-web-1"]["ansible_host"]; v != "10.0.1.10" {
		t.Errorf("host var = %q", v)
	}
}
