package query

import (
	"testing"

	"github.com/get-tony/ansible-query/internal/inventory"
)

func mustEngine(t *testing.T) *Engine {
	inv := &inventory.Inventory{
		Root: &inventory.Node{Name: "all", IsGroup: true, Children: []*inventory.Node{
			{Name: "prod_web", IsGroup: true, Children: []*inventory.Node{
				{Name: "prod-web-1", IsGroup: false, Vars: map[string]string{"ansible_host": "10.0.1.10", "env": "production", "role": "web"}},
				{Name: "prod-web-2", IsGroup: false, Vars: map[string]string{"ansible_host": "10.0.1.11", "env": "production", "role": "web"}},
			}},
			{Name: "monitoring", IsGroup: true, Children: []*inventory.Node{
				{Name: "prod-web-1", IsGroup: false},
				{Name: "monitor-1", IsGroup: false, Vars: map[string]string{"ansible_host": "10.0.2.10", "role": "monitoring"}},
			}},
		}},
	}
	return NewEngine(inv)
}

func TestEngine_HostsInGroup(t *testing.T) {
	e := mustEngine(t)
	r := e.HostsInGroup("prod_web")
	if len(r.Hosts) != 2 {
		t.Errorf("hosts = %v", r.Hosts)
	}
}

func TestEngine_GroupsContainingHost(t *testing.T) {
	e := mustEngine(t)
	r := e.GroupsContainingHost("prod-web-1")
	if len(r.Groups) < 2 {
		t.Errorf("groups = %v", r.Groups)
	}
}

func TestEngine_VarsForHost(t *testing.T) {
	e := mustEngine(t)
	r := e.VarsForHost("prod-web-1")
	if r.Vars["ansible_host"] != "10.0.1.10" {
		t.Errorf("vars = %v", r.Vars)
	}
}

func TestEngine_HostsInGroupWhere(t *testing.T) {
	e := mustEngine(t)
	r := e.HostsInGroupWhere("prod_web", "env", "production")
	if len(r.Hosts) != 2 {
		t.Errorf("hosts = %v", r.Hosts)
	}
}
