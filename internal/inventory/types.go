package inventory

// Node represents either a group or a host in the inventory tree.
type Node struct {
	Name      string            // Group or host name
	IsGroup   bool              // true for groups, false for hosts
	Parent    *Node             // Parent group (nil for root)
	Children  []*Node           // Child groups and hosts
	Vars      map[string]string // Variables (for hosts and groups)
}

// Inventory holds the root and lookup structures.
type Inventory struct {
	Root *Node
}
