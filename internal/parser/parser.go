package parser

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/get-tony/ansible-query/internal/inventory"
)

// Parse reads ansible-inventory --graph --vars output and returns an Inventory.
// Fails closed on malformed input: returns error, no partial results.
func Parse(r io.Reader) (*inventory.Inventory, error) {
	scanner := bufio.NewScanner(r)
	// Limit line length to prevent unbounded memory (e.g. from fuzzing)
	const maxLineLen = 1 << 20
	scanner.Buffer(make([]byte, 64*1024), maxLineLen)

	var root *inventory.Node
	var stack []*inventory.Node
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if line == "" {
			continue
		}

		depth, prefix, name, isVar, varKey, varVal, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNum, err)
		}

		if isVar {
			if len(stack) == 0 {
				return nil, fmt.Errorf("line %d: variable without parent", lineNum)
			}
			cur := stack[len(stack)-1]
			if cur.Vars == nil {
				cur.Vars = make(map[string]string)
			}
			cur.Vars[varKey] = varVal
			continue
		}

		node := &inventory.Node{
			Name:    name,
			IsGroup: strings.HasPrefix(prefix, "@") || strings.HasPrefix(name, "@"),
		}
		if node.IsGroup {
			node.Name = strings.TrimPrefix(strings.TrimSuffix(name, ":"), "@")
		}

		if root == nil {
			if depth != 0 || !node.IsGroup {
				return nil, fmt.Errorf("line %d: root must be a group", lineNum)
			}
			root = node
			stack = []*inventory.Node{root}
			continue
		}

		// Pop stack to get parent at depth-1
		for len(stack) > depth {
			stack = stack[:len(stack)-1]
		}
		if depth == 0 || depth > len(stack) {
			return nil, fmt.Errorf("line %d: invalid indent (depth %d)", lineNum, depth)
		}
		parent := stack[depth-1]
		if depth != len(stack) {
			return nil, fmt.Errorf("line %d: unexpected indent (depth %d, stack %d)", lineNum, depth, len(stack))
		}
		node.Parent = parent
		parent.Children = append(parent.Children, node)
		stack = append(stack, node)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	if root == nil {
		return nil, errors.New("empty input")
	}
	return &inventory.Inventory{Root: root}, nil
}

// Line patterns for ansible-inventory --graph --vars output.
// Root: @groupname: (no leading |--)
// Children: indent with N pipes (including the one in |--), then content. Depth = pipe count.
var (
	rootGroupRE = regexp.MustCompile(`^@([\w\-]+):\s*$`)
	groupLineRE = regexp.MustCompile(`^(\s*(?:\|\s*)*\|\-+)@([\w\-]+):?\s*$`)
	hostLineRE  = regexp.MustCompile(`^(\s*(?:\|\s*)*\|\-+)([\w\-\.]+)\s*$`)
	varLineRE   = regexp.MustCompile(`^(\s*(?:\|\s*)*\|\-+)\{([^=]+)\s*=\s*(.*)\}\s*$`)
)

func parseLine(line string) (depth int, prefix, name string, isVar bool, varKey, varVal string, err error) {
	// Root group: @all: or @somename:
	if rootGroupRE.MatchString(line) {
		sub := rootGroupRE.FindStringSubmatch(line)
		depth = 0
		prefix = "@"
		name = "@" + sub[1]
		return
	}
	if varLineRE.MatchString(line) {
		sub := varLineRE.FindStringSubmatch(line)
		if len(sub) != 4 {
			err = errors.New("malformed variable line")
			return
		}
		depth = countDepth(sub[1])
		varKey = strings.TrimSpace(sub[2])
		varVal = strings.TrimSpace(sub[3])
		isVar = true
		return
	}
	if groupLineRE.MatchString(line) {
		sub := groupLineRE.FindStringSubmatch(line)
		if len(sub) != 3 {
			err = errors.New("malformed group line")
			return
		}
		depth = countDepth(sub[1])
		nm := sub[2]
		prefix = "@"
		name = "@" + strings.TrimSuffix(nm, ":")
		return
	}
	if hostLineRE.MatchString(line) {
		sub := hostLineRE.FindStringSubmatch(line)
		if len(sub) != 3 {
			err = errors.New("malformed host line")
			return
		}
		nm := sub[2]
		if strings.HasPrefix(nm, "@") {
			err = errors.New("host name cannot start with @")
			return
		}
		depth = countDepth(sub[1])
		name = nm
		return
	}
	err = errors.New("unrecognized line format")
	return
}

// countDepth counts tree depth from the leading indent (e.g. "  |  |" -> 2).
func countDepth(indent string) int {
	return strings.Count(indent, "|")
}
