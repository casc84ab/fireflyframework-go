package config

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// YAMLSource loads a YAML file (or returns nothing when absent and
// Optional is true). The YAML is parsed by a small embedded scanner —
// no third-party dependency. Supports the subset of YAML that
// configuration files use: mappings, scalars, nested mappings, sequences
// of scalars. Aliases / anchors / multi-doc / tags / flow sequences are
// not supported (deliberate — bring your own parser if you need them).
type YAMLSource struct {
	Path     string
	Optional bool
}

// FromYAML returns a YAMLSource that reads path. The file is required
// by default; pair with [YAMLSource.Optional] = true to make it absence-tolerant.
func FromYAML(path string) *YAMLSource { return &YAMLSource{Path: path} }

// FromOptionalYAML returns a YAMLSource that tolerates absence.
func FromOptionalYAML(path string) *YAMLSource { return &YAMLSource{Path: path, Optional: true} }

// Name implements [Source].
func (y *YAMLSource) Name() string { return "yaml(" + y.Path + ")" }

// Load implements [Source].
func (y *YAMLSource) Load(_ context.Context) (map[string]string, error) {
	data, err := os.ReadFile(y.Path)
	if err != nil {
		if os.IsNotExist(err) && y.Optional {
			return map[string]string{}, nil
		}
		return nil, err
	}
	return parseYAML(data)
}

// parseYAML is a tiny YAML subset parser sufficient for the
// configuration shape Firefly uses. Returns a flat dot-keyed map.
func parseYAML(b []byte) (map[string]string, error) {
	out := make(map[string]string)
	type frame struct {
		indent int
		key    string
	}
	var stack []frame

	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	var seqKey string
	var seqIndent int
	var seqValues []string
	flushSeq := func() {
		if seqKey != "" {
			out[seqKey] = strings.Join(seqValues, ",")
			seqKey = ""
			seqValues = nil
		}
	}

	for _, raw := range lines {
		line := raw
		// Strip comments.
		for i, c := range line {
			if c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
				line = line[:i]
				break
			}
		}
		// Trim trailing whitespace only — leading whitespace is the indent.
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		indent := 0
		for indent < len(line) && line[indent] == ' ' {
			indent++
		}
		body := line[indent:]

		// Sequence item.
		if strings.HasPrefix(body, "- ") {
			if seqKey == "" || indent < seqIndent {
				return nil, fmt.Errorf("firefly/config: orphan sequence item: %q", line)
			}
			seqValues = append(seqValues, scalar(strings.TrimSpace(body[2:])))
			continue
		}
		// Anything else flushes a pending sequence.
		flushSeq()
		seqIndent = 0

		// Pop frames whose indent is >= this one.
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}

		colon := strings.IndexByte(body, ':')
		if colon < 0 {
			return nil, fmt.Errorf("firefly/config: malformed YAML: %q", line)
		}
		key := strings.TrimSpace(body[:colon])
		value := strings.TrimSpace(body[colon+1:])
		full := key
		if len(stack) > 0 {
			full = stack[len(stack)-1].key + "." + key
		}
		full = strings.ToLower(full)

		if value == "" {
			// Mapping start.
			stack = append(stack, frame{indent: indent, key: full})
			// Speculatively start a sequence; if not followed by "- " items,
			// we'll discard via flushSeq later.
			seqKey = full
			seqIndent = indent + 1
			seqValues = nil
			continue
		}

		out[full] = scalar(value)
		seqKey = ""
	}
	flushSeq()
	return out, nil
}

func scalar(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			s = s[1 : len(s)-1]
		}
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return s
	}
	return s
}
