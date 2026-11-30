package talplate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Vars is the value of a "vars" key: a mapping, or a list of mappings and
// files ("@./file.yaml"). The sources are merged in order, the later one wins.
type Vars []VarsSource

// VarsSource is a file, or else values written in the inventory.
type VarsSource struct {
	File   string
	Values *yaml.Node
}

// UnmarshalYAML reads both forms of "vars".
func (v *Vars) UnmarshalYAML(node *yaml.Node) error {
	items := []*yaml.Node{node}
	if node.Kind == yaml.SequenceNode {
		items = node.Content
	}
	for _, item := range items {
		var src VarsSource
		switch {
		case item.Kind == yaml.MappingNode:
			src.Values = item
		case node.Kind == yaml.SequenceNode && item.Kind == yaml.ScalarNode && item.Tag == "!!str" && strings.TrimPrefix(item.Value, "@") != "":
			src.File = item.Value
		default:
			return fmt.Errorf("line %d: vars must be a mapping, or a list of mappings and files", item.Line)
		}
		*v = append(*v, src)
	}
	return nil
}

// loadVars merges the sources into dst. Only the top level is merged: a key
// replaces the whole earlier value. With evaluate, the values written in the
// inventory are templates, rendered one by one with what is in dst by then. The
// content of a file is never a template.
func (inv *Inventory) loadVars(ctx context.Context, dst map[string]any, vars Vars, evaluate bool) error {
	for _, src := range vars {
		if src.File != "" {
			path := inv.Resolve(src.File)
			data, err := inv.readMaybeSops(ctx, path)
			if err != nil {
				return fmt.Errorf("vars: %w", err)
			}
			values, err := varsMapping(data)
			if err != nil {
				return fmt.Errorf("vars file %s: %w", inv.display(path), err)
			}
			maps.Copy(dst, values)
			continue
		}
		if !evaluate {
			var values map[string]any
			if err := src.Values.Decode(&values); err != nil {
				return fmt.Errorf("vars: %w", err)
			}
			maps.Copy(dst, values)
			continue
		}
		pairs := src.Values.Content
		for i := 0; i+1 < len(pairs); i += 2 {
			var key string
			if err := pairs[i].Decode(&key); err != nil {
				return fmt.Errorf("vars: %w", err)
			}
			value, err := eval(pairs[i+1], dst)
			if err != nil {
				return fmt.Errorf("vars.%s: %w", key, err)
			}
			dst[key] = value
		}
	}
	return nil
}

func hasTemplate(n *yaml.Node) bool {
	if n.Kind == yaml.ScalarNode {
		return strings.Contains(n.Value, "{{")
	}
	for _, c := range n.Content {
		if hasTemplate(c) {
			return true
		}
	}
	return false
}

// unquoted finds a "{{ ... }}" written without quotes: YAML reads it as a
// mapping whose key is a mapping.
func unquoted(n *yaml.Node) bool {
	if n.Kind == yaml.MappingNode {
		for i := 0; i < len(n.Content); i += 2 {
			if n.Content[i].Kind == yaml.MappingNode {
				return true
			}
		}
	}
	return slices.ContainsFunc(n.Content, unquoted)
}

// eval returns the value of a node of "vars". A templated string stays a string
// unless it is tagged !!int or !!bool.
func eval(n *yaml.Node, vars map[string]any) (any, error) {
	if !hasTemplate(n) {
		var v any
		err := n.Decode(&v)
		return v, err
	}
	switch n.Kind {
	case yaml.ScalarNode:
		out, err := Render(fmt.Sprintf("line %d", n.Line), []byte(n.Value), map[string]any{"Vars": vars})
		if err != nil {
			return nil, err
		}
		text := string(out)
		switch n.Tag {
		case "!!str":
			return text, nil
		case "!!int":
			i, err := strconv.Atoi(strings.TrimSpace(text))
			if err != nil {
				return nil, errors.New("the result of a !!int value is not a whole number")
			}
			return i, nil
		case "!!bool":
			switch strings.TrimSpace(text) {
			case "true":
				return true, nil
			case "false":
				return false, nil
			}
			return nil, errors.New("the result of a !!bool value is not true or false")
		}
		return nil, fmt.Errorf("a template cannot have the tag %s (only !!int and !!bool)", n.Tag)
	case yaml.SequenceNode:
		list := make([]any, len(n.Content))
		for i, c := range n.Content {
			v, err := eval(c, vars)
			if err != nil {
				return nil, err
			}
			list[i] = v
		}
		return list, nil
	case yaml.MappingNode:
		m := map[string]any{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			v, err := eval(n.Content[i+1], vars)
			if err != nil {
				return nil, err
			}
			m[n.Content[i].Value] = v
		}
		return m, nil
	}
	return nil, errors.New("this form of value cannot hold a template")
}

// splitVars cuts the top-level "vars" block out of the text of an inventory. In
// rest its lines are empty, so that line numbers stay.
func splitVars(data []byte) (block, rest []byte, err error) {
	lines := strings.SplitAfter(string(data), "\n")
	var cut, kept strings.Builder
	in, found := false, false
	for _, line := range lines {
		bare := strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(bare, "vars:"):
			if found {
				return nil, nil, errors.New("vars is declared twice")
			}
			in, found = true, true
		case in && !continuesBlock(bare):
			in = false
		}
		if in {
			cut.WriteString(line)
			if strings.HasSuffix(line, "\n") {
				kept.WriteString("\n")
			}
		} else {
			kept.WriteString(line)
		}
	}
	return []byte(cut.String()), []byte(kept.String()), nil
}

// continuesBlock reports whether a line still belongs to a top-level key: it is
// empty, indented, a comment, or an item of a list written without indent.
func continuesBlock(line string) bool {
	return line == "" || line[0] == ' ' || line[0] == '\t' || line[0] == '#' ||
		line == "-" || strings.HasPrefix(line, "- ")
}

// varsMapping reads a values file. The errors never quote the content, which may
// be secret.
func varsMapping(data []byte) (map[string]any, error) {
	bad := errors.New("must hold one YAML mapping")
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc, extra any
	if dec.Decode(&doc) != nil || !errors.Is(dec.Decode(&extra), io.EOF) {
		return nil, bad
	}
	values, ok := doc.(map[string]any)
	if !ok {
		return nil, bad
	}
	return values, nil
}
