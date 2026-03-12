package query

import (
	"github.com/get-tony/ansible-query/internal/inventory"
)

// Result holds query output.
type Result struct {
	Hosts  []string
	Groups []string
	Vars   map[string]string
}

// Engine runs queries against an indexed inventory.
type Engine struct {
	Idx *inventory.Index
}

// NewEngine creates an engine from an inventory.
func NewEngine(inv *inventory.Inventory) *Engine {
	return &Engine{Idx: inventory.BuildIndex(inv)}
}

// HostsInGroup returns hosts belonging to the given group.
func (e *Engine) HostsInGroup(group string) *Result {
	hosts := e.Idx.GroupToHosts[group]
	if hosts == nil {
		hosts = []string{}
	}
	return &Result{Hosts: hosts}
}

// HostsInGroupWhere returns hosts in the group where var matches value.
func (e *Engine) HostsInGroupWhere(group, varName, varVal string) *Result {
	hosts := e.Idx.GroupToHosts[group]
	var filtered []string
	for _, h := range hosts {
		if v, ok := e.Idx.HostVars[h]; ok && v[varName] == varVal {
			filtered = append(filtered, h)
		}
	}
	return &Result{Hosts: filtered}
}

// GroupsContainingHost returns groups that contain the given host.
func (e *Engine) GroupsContainingHost(host string) *Result {
	groups := e.Idx.HostToGroups[host]
	if groups == nil {
		groups = []string{}
	}
	return &Result{Groups: groups}
}

// VarsForHost returns variables for the given host.
func (e *Engine) VarsForHost(host string) *Result {
	vars := e.Idx.HostVars[host]
	if vars == nil {
		vars = map[string]string{}
	}
	return &Result{Vars: vars}
}

// VarsInGroup returns variables for the given group.
func (e *Engine) VarsInGroup(group string) *Result {
	vars := e.Idx.GroupVars[group]
	if vars == nil {
		vars = map[string]string{}
	}
	return &Result{Vars: vars}
}
