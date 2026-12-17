package talplate

import (
	"strings"
	"testing"
)

// The functions of sprig that depend on the process or on the moment are not
// there; the others are.
func TestRenderIsHermetic(t *testing.T) {
	t.Setenv("TALPLATE_PROBE", "value-123")
	for _, text := range []string{
		`{{ env "TALPLATE_PROBE" }}`,
		`{{ expandenv "$TALPLATE_PROBE" }}`,
		`{{ now }}`,
		`{{ date "2006" now }}`,
		`{{ randAlphaNum 8 }}`,
		`{{ uuidv4 }}`,
		`{{ getHostByName "localhost" }}`,
	} {
		out, err := Render("t", []byte(text), map[string]any{})
		if err == nil || !strings.Contains(err.Error(), "not defined") {
			t.Errorf("%s: want a parse error, got %q, %v", text, out, err)
		}
		if strings.Contains(string(out), "value-123") {
			t.Errorf("%s leaked the environment", text)
		}
	}
	out, err := Render("t", []byte(`{{ upper "a" }}-{{ default "x" .Vars.none }}`), map[string]any{"Vars": map[string]any{"none": ""}})
	if err != nil || string(out) != "A-x" {
		t.Errorf("a repeatable function: %q, %v", out, err)
	}
}
