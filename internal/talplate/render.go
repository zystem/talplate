package talplate

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"gopkg.in/yaml.v3"
)

// baseDocs indexes the documents of a base config by kind. A kind that appears
// more than once is left out, and so is the v1alpha1 document (it has no kind
// and holds keys and tokens).
func baseDocs(config []byte) (map[string]any, error) {
	docs := map[string]any{}
	count := map[string]int{}
	dec := yaml.NewDecoder(bytes.NewReader(config))
	for {
		var doc map[string]any
		if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("base config: %w", err)
		}
		if kind, ok := doc["kind"].(string); ok {
			count[kind]++
			docs[kind] = doc
		}
	}
	for kind, n := range count {
		if n > 1 {
			delete(docs, kind)
		}
	}
	return docs, nil
}

// templateData is what a patch template sees. It is built from maps, so that a
// name that does not exist is an error and never an empty string.
func (inv *Inventory) templateData(n Node, vars, docs map[string]any) map[string]any {
	return map[string]any{
		"ClusterName": inv.ClusterName,
		"Endpoint":    inv.Endpoint,
		"Node": map[string]any{
			"Name":    n.Name,
			"Address": n.Address,
			"Role":    n.Role,
		},
		"Vars": vars,
		"Docs": docs,
		// The two names kept from talhelper.
		"MachineConfig": map[string]any{"MachineType": n.Role},
		"ClusterConfig": map[string]any{"ClusterName": inv.ClusterName},
	}
}

// Render executes one patch template. Only the repeatable functions of sprig are
// there: no env, no clock, no random values, no DNS. A template can then not read
// the environment of the process, and the same inventory gives the same configs.
func Render(name string, text []byte, data map[string]any) ([]byte, error) {
	t, err := template.New(name).Funcs(sprig.HermeticTxtFuncMap()).Option("missingkey=error").Parse(string(text))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := t.Execute(&out, data); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// hasContent reports whether a rendered patch holds anything. talosctl refuses
// a patch without content, so such a patch is dropped. A list at the top is a
// JSON patch, which multi-document configs do not take.
func hasContent(patch []byte) (bool, error) {
	dec := yaml.NewDecoder(bytes.NewReader(patch))
	found := false
	for {
		var doc any
		if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
			return found, nil
		} else if err != nil {
			return false, fmt.Errorf("the rendered patch is not valid YAML: %w", err)
		}
		switch doc.(type) {
		case nil:
		case map[string]any:
			found = true
		default:
			return false, errors.New("the rendered patch is not a mapping (JSON patches are not supported)")
		}
	}
}
