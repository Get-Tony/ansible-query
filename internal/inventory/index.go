package inventory

// Index holds precomputed lookups for fast queries.
type Index struct {
	GroupToHosts map[string][]string // group name -> list of host names (direct + inherited)
	HostToGroups map[string][]string // host name -> list of group names it belongs to
	HostVars     map[string]map[string]string // host name -> vars (with inheritance)
	GroupVars    map[string]map[string]string // group name -> vars
}

// BuildIndex walks the inventory tree and builds lookup maps.
func BuildIndex(inv *Inventory) *Index {
	idx := &Index{
		GroupToHosts: make(map[string][]string),
		HostToGroups: make(map[string][]string),
		HostVars:     make(map[string]map[string]string),
		GroupVars:    make(map[string]map[string]string),
	}
	if inv == nil || inv.Root == nil {
		return idx
	}
	buildIndexRec(inv.Root, nil, idx)
	for gn, hosts := range idx.GroupToHosts {
		idx.GroupToHosts[gn] = dedup(hosts)
	}
	for hn, groups := range idx.HostToGroups {
		idx.HostToGroups[hn] = dedup(groups)
	}
	return idx
}

func buildIndexRec(n *Node, parents []*Node, idx *Index) {
	if n.IsGroup {
		groupName := n.Name
		curParents := append(parents, n)
		if n.Vars != nil && len(n.Vars) > 0 {
			idx.GroupVars[groupName] = copyMap(n.Vars)
		}
		inheritGroupVars(idx.GroupVars, curParents, groupName)
		for _, c := range n.Children {
			buildIndexRec(c, curParents, idx)
		}
		return
	}
	hostName := n.Name
	for _, p := range parents {
		gn := p.Name
		idx.GroupToHosts[gn] = append(idx.GroupToHosts[gn], hostName)
		idx.HostToGroups[hostName] = append(idx.HostToGroups[hostName], gn)
	}
	if n.Vars != nil && len(n.Vars) > 0 {
		idx.HostVars[hostName] = copyMap(n.Vars)
	}
	inheritHostVars(idx.HostVars, idx.GroupVars, parents, hostName)
}

func copyMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func inheritHostVars(hostVars, groupVars map[string]map[string]string, parents []*Node, hostName string) {
	merged := make(map[string]string)
	for i := len(parents) - 1; i >= 0; i-- {
		gn := parents[i].Name
		if gv, ok := groupVars[gn]; ok {
			for k, v := range gv {
				if _, exists := merged[k]; !exists {
					merged[k] = v
				}
			}
		}
	}
	if hv, ok := hostVars[hostName]; ok {
		for k, v := range hv {
			merged[k] = v
		}
	}
	hostVars[hostName] = merged
}

func inheritGroupVars(groupVars map[string]map[string]string, parents []*Node, groupName string) {
	if _, ok := groupVars[groupName]; ok {
		return
	}
	merged := make(map[string]string)
	for i := len(parents) - 1; i >= 0; i-- {
		gn := parents[i].Name
		if gv, ok := groupVars[gn]; ok {
			for k, v := range gv {
				if _, exists := merged[k]; !exists {
					merged[k] = v
				}
			}
		}
	}
	if len(merged) > 0 {
		groupVars[groupName] = merged
	}
}

func dedup(ss []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range ss {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
