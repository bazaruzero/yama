package config

import (
	"bytes"
	"errors"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Inspect postgres.password even in duplicate or merged mappings that the
// strict decoder rejected. A node can belong to both levels via aliases.
func hasPasswordAlias(data []byte) bool {
	if bytes.IndexByte(data, '*') < 0 {
		return false
	}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil {
		return false // Malformed YAML diagnostics have no field names.
	}
	type lookup struct {
		node  *yaml.Node
		field string
	}
	seen := make(map[lookup]bool)
	var walk func(*yaml.Node, string) bool
	walk = func(n *yaml.Node, field string) bool {
		n = resolveYAMLAlias(n)
		step := lookup{n, field}
		if seen[step] {
			return false
		}
		seen[step] = true
		if n.Kind != yaml.MappingNode {
			// The document root and merge sequences contain mappings.
			for _, child := range n.Content {
				if walk(child, field) {
					return true
				}
			}
			return false
		}
		for i := 0; i < len(n.Content); i += 2 {
			key, value := resolveYAMLAlias(n.Content[i]), n.Content[i+1]
			if key.ShortTag() == "!!merge" && walk(value, field) {
				return true
			}
			var name string
			if key.Kind != yaml.ScalarNode || key.Decode(&name) != nil || name != field {
				continue
			}
			if field == "postgres" && walk(value, "password") || field == "password" && value.Kind == yaml.AliasNode {
				return true
			}
		}
		return false
	}
	return walk(&doc, "postgres")
}

type passwordDocument struct {
	doc      yaml.Node
	postgres *yaml.Node
	password int
}

// Check both mappings along the path. A merge may hide another password
// that would become active when the direct field is removed.
func readPasswordDocument(data []byte) (*passwordDocument, error) {
	d := &passwordDocument{}
	invalid := errors.New("expected direct YAML fields without password aliases or merges")
	if yaml.Unmarshal(data, &d.doc) != nil || len(d.doc.Content) != 1 {
		return nil, invalid
	}
	root := d.doc.Content[0]
	pg := directField(root, "postgres")
	if pg < 0 {
		return nil, invalid
	}
	d.postgres = root.Content[pg+1]
	d.password = directField(d.postgres, "password")
	if d.password < 0 || d.postgres.Content[d.password+1].Kind != yaml.ScalarNode {
		return nil, invalid
	}
	return d, nil
}

func directField(mapping *yaml.Node, name string) int {
	if mapping.Kind != yaml.MappingNode {
		return -1
	}
	index := -1
	for i := 0; i < len(mapping.Content); i += 2 {
		key, value := mapping.Content[i], mapping.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
			return -1
		}
		if key.Value == name {
			if key.Anchor != "" || value.Anchor != "" || value.Kind == yaml.AliasNode {
				return -1
			}
			index = i
		}
	}
	return index
}

func (d *passwordDocument) sanitized(data []byte) ([]byte, error) {
	fields := d.postgres.Content
	i := d.password
	key, value := fields[i], fields[i+1]
	// Inline comments leave with the password. Keep standalone comments,
	// even when yaml.v3 attached them to the removed key or value.
	fields = slices.Delete(fields, i, i+2)
	d.postgres.Content = fields
	keep := strings.TrimSpace(strings.Join([]string{key.HeadComment, key.FootComment, value.HeadComment, value.FootComment}, "\n"))
	if keep != "" {
		if i < len(fields) {
			fields[i].HeadComment = strings.TrimSpace(keep + "\n" + fields[i].HeadComment)
		} else if i > 0 {
			fields[i-2].FootComment = strings.TrimSpace(fields[i-2].FootComment + "\n" + keep)
		}
	}
	valid := func(data []byte) bool {
		var check yaml.Node
		return yaml.Unmarshal(data, &check) == nil && sameSettings(&d.doc, &check) &&
			slices.Equal(yamlComments(&d.doc), yamlComments(&check))
	}
	if d.postgres.Style&yaml.FlowStyle == 0 && key.Line == value.Line {
		if clean := withoutPasswordLine(data, key, value); clean != nil && valid(clean) {
			return clean, nil
		}
	}

	// Re-encoding for flow mappings and multiline values affects the whole file.
	preserveOpeningComments(data, &d.doc)
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if enc.Encode(&d.doc) != nil || enc.Close() != nil || !valid(out.Bytes()) {
		return nil, errors.New("cannot preserve settings and comments during password import")
	}
	return out.Bytes(), nil
}

// Locate an LF or CRLF line. Fall back to nodes alone if YAML and
// bytes.Lines would count line breaks differently.
func settingsLine(data []byte, number int) (int, []byte) {
	start := 0
	for line := range bytes.Lines(data) {
		if bytes.ContainsAny(bytes.TrimSuffix(line, []byte("\r\n")), "\r\u0085\u2028\u2029") {
			break
		}
		if number == 1 {
			return start, line
		}
		number--
		start += len(line)
	}
	return 0, nil
}

// yaml.v3 drops comments immediately after opening braces. Match YAML's
// line breaks so a comment can never include text from the following line.
func preserveOpeningComments(data []byte, doc *yaml.Node) {
	normalize := strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")
	remaining := normalize.Replace(string(data))
	number := 0
	var line string
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		if n.Kind == yaml.MappingNode && n.Style&yaml.FlowStyle != 0 &&
			(len(n.Content) == 0 || n.Line < n.Content[0].Line) {
			for number < n.Line {
				line, remaining, _ = strings.Cut(remaining, "\n")
				number++
			}
			runes := []rune(line)
			if n.Column <= len(runes) && runes[n.Column-1] == '{' {
				if tail := strings.TrimSpace(string(runes[n.Column:])); strings.HasPrefix(tail, "#") {
					n.HeadComment = strings.TrimSpace(n.HeadComment + "\n" + tail)
				}
			}
		}
		for _, child := range n.Content {
			walk(child)
		}
	}
	walk(doc)
}

// YAML nodes give only start positions. Check that the line on its own
// contains the complete entry before preserving all other bytes verbatim.
func withoutPasswordLine(data []byte, key, value *yaml.Node) []byte {
	start, line := settingsLine(data, key.Line)
	var doc yaml.Node
	if yaml.Unmarshal(line, &doc) != nil || len(doc.Content) != 1 {
		return nil
	}
	m := doc.Content[0]
	if m.Kind != yaml.MappingNode || len(m.Content) != 2 ||
		!sameSettings(key, m.Content[0]) || !sameSettings(value, m.Content[1]) {
		return nil
	}
	return slices.Concat(data[:start], data[start+len(line):])
}

// Compare the actual node sequences, including scalar text, tags and order.
// Line numbers and quoting can differ after serialization.
func sameSettings(a, b *yaml.Node) bool {
	return a.Kind == b.Kind && a.Tag == b.Tag && a.Anchor == b.Anchor && a.Value == b.Value &&
		slices.EqualFunc(a.Content, b.Content, sameSettings)
}

func yamlComments(doc *yaml.Node) []string {
	var lines []string
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		for _, comment := range []string{n.HeadComment, n.LineComment, n.FootComment} {
			for line := range strings.SplitSeq(comment, "\n") {
				if line = strings.TrimSpace(line); line != "" {
					lines = append(lines, line)
				}
			}
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(doc)
	slices.Sort(lines)
	return lines
}
