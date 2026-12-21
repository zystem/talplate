package talplate

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Error messages end up in terminals and CI logs. Two things keep secrets out
// of them: values known to be secret are cut out of every message, and values
// that a YAML or talosctl message quotes are masked whether known or not.

const masked = "<redacted>"

// shortest is the length below which a value is not searched for: cutting out
// "true" or "1" would destroy the message and protect nothing.
const shortest = 6

var secretKeyRe = regexp.MustCompile(`(?i)pass|token|secret|key|auth|credential`)

// addSecrets remembers the strings of a YAML text as secret.
func (inv *Inventory) addSecrets(data []byte) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc any
		if err := dec.Decode(&doc); errors.Is(err, io.EOF) || err != nil {
			return
		}
		inv.addSecretValue(doc)
	}
}

func (inv *Inventory) addSecretValue(v any) {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			// These name the document and are not secrets.
			if k != "apiVersion" && k != "kind" && k != "sops" {
				inv.addSecretValue(x)
			}
		}
	case []any:
		for _, x := range v {
			inv.addSecretValue(x)
		}
	case string:
		if inv.secrets == nil {
			inv.secrets = map[string]bool{}
		}
		// Each line too: a message may quote one line of a key.
		for _, line := range append(strings.Split(v, "\n"), v) {
			if line = strings.TrimSpace(line); len(line) >= shortest {
				inv.secrets[line] = true
			}
		}
	}
}

// addSecretsByName remembers the values whose key says that they are secret.
func (inv *Inventory) addSecretsByName(v any) {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if secretKeyRe.MatchString(k) {
				inv.addSecretValue(x)
			} else {
				inv.addSecretsByName(x)
			}
		}
	case []any:
		for _, x := range v {
			inv.addSecretsByName(x)
		}
	}
}

// redact returns err with the known secrets cut out of its text, and the values that
// a message quotes masked.
//
// Every match is found in the original text and the overlapping ones are joined
// before anything is replaced: two secrets that overlap ("abcdef" and "defxyz" in
// "abcdefxyz") leave no part of either behind, and a mask is never searched again.
func (inv *Inventory) redact(err error) error {
	if err == nil {
		return nil
	}
	orig := err.Error()
	var spans [][2]int
	for _, m := range quotedRe.FindAllStringSubmatchIndex(orig, -1) {
		spans = append(spans, [2]int{m[3], m[1]}) // from the first backtick to the last
	}
	for s := range inv.secrets {
		if s == "" {
			continue
		}
		for from := 0; ; {
			i := strings.Index(orig[from:], s)
			if i < 0 {
				break
			}
			spans = append(spans, [2]int{from + i, from + i + len(s)})
			from += i + 1 // the next match may overlap this one
		}
	}
	if len(spans) == 0 {
		return err
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return a[0] - b[0] })
	var out strings.Builder
	end := 0
	for i := 0; i < len(spans); {
		start, stop := spans[i][0], spans[i][1]
		for i++; i < len(spans) && spans[i][0] <= stop; i++ {
			stop = max(stop, spans[i][1])
		}
		out.WriteString(orig[end:start])
		out.WriteString(masked)
		end = stop
	}
	out.WriteString(orig[end:])
	return errors.New(out.String())
}

// yaml.v3 and talosctl quote a value as `value`.
var quotedRe = regexp.MustCompile("(!!\\w+ )`[^`]*`")

var keyLineRe = regexp.MustCompile(`^(\s*(?:- )?[A-Za-z0-9_./$-]+:)(\s.*)?$`)

// maskDecoding masks the values in the piece of a document that talosctl prints
// after "unknown keys found during decoding:". The keys stay: they say what is
// wrong.
func maskDecoding(stderr string) string {
	const marker = "during decoding:"
	i := strings.Index(stderr, marker)
	if i < 0 {
		return stderr
	}
	head, tail := stderr[:i+len(marker)], stderr[i+len(marker):]
	lines := strings.Split(tail, "\n")
	for n, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if m := keyLineRe.FindStringSubmatch(line); m != nil {
			if strings.TrimSpace(m[2]) != "" {
				lines[n] = m[1] + " " + masked
			}
			continue
		}
		// A list item or a line of a long value.
		lines[n] = line[:len(line)-len(strings.TrimLeft(line, " \t"))] + masked
	}
	return head + strings.Join(lines, "\n")
}
