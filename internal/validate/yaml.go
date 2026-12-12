package validate

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// mapping is a YAML mapping with string keys, in the order they were written.
type mapping struct {
	keys   []string
	values map[string]*yaml.Node
}

func (m mapping) has(key string) bool { return m.values[key] != nil }

// parseMapping reads one YAML document whose top level is a mapping.
func parseMapping(data []byte) (mapping, error) {
	if !utf8.Valid(data) {
		return mapping{}, errors.New("is not UTF-8")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
		return mapping{}, errors.New("is empty")
	} else if err != nil {
		return mapping{}, fmt.Errorf("is not YAML: %w", err)
	}
	if err := dec.Decode(new(yaml.Node)); err == nil {
		return mapping{}, errors.New("holds more than one YAML document")
	} else if !errors.Is(err, io.EOF) {
		return mapping{}, fmt.Errorf("is not YAML: %w", err)
	}
	if err := uniqueKeys(doc.Content[0]); err != nil {
		return mapping{}, err
	}
	return asMapping(doc.Content[0])
}

// uniqueKeys looks for a key that is twice in a mapping, at any depth. The
// library doesn't when it decodes to nodes.
func uniqueKeys(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		type key struct{ kind, value string }
		seen := map[key]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := deref(n.Content[i])
			if k.Kind != yaml.ScalarNode {
				continue
			}
			id := key{typeOf(k), k.Value}
			if seen[id] {
				return fmt.Errorf("has the key %q twice in one mapping, on line %d", k.Value, k.Line)
			}
			seen[id] = true
		}
	}
	for _, c := range n.Content {
		if err := uniqueKeys(c); err != nil {
			return err
		}
	}
	return nil
}

func asMapping(n *yaml.Node) (mapping, error) {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return mapping{}, errors.New("is not a mapping")
	}
	m := mapping{values: map[string]*yaml.Node{}}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := deref(n.Content[i])
		if typeOf(key) != "string" {
			return mapping{}, fmt.Errorf("has a key that is not a string on line %d", n.Content[i].Line)
		}
		m.keys = append(m.keys, key.Value)
		m.values[key.Value] = n.Content[i+1]
	}
	return m, nil
}

func deref(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

// The scalars of the YAML 1.2 core schema that are not strings. The library
// resolves some plain scalars by YAML 1.1, such as dates, so its own answer is
// not used.
var (
	nullScalar  = regexp.MustCompile(`^(~|null|Null|NULL|)$`)
	boolScalar  = regexp.MustCompile(`^(true|True|TRUE|false|False|FALSE)$`)
	intScalar   = regexp.MustCompile(`^([-+]?[0-9]+|0o[0-7]+|0x[0-9a-fA-F]+)$`)
	floatScalar = regexp.MustCompile(`^([-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?|[-+]?\.(inf|Inf|INF)|\.(nan|NaN|NAN))$`)
)

func typeOf(n *yaml.Node) string {
	n = deref(n)
	switch {
	case n == nil:
		return "nothing"
	case n.Kind == yaml.MappingNode:
		return "mapping"
	case n.Kind == yaml.SequenceNode:
		return "list"
	case n.Style&yaml.TaggedStyle != 0:
		if n.ShortTag() == "!!str" {
			return "string"
		}
		return n.ShortTag()
	case n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0:
		return "string"
	case nullScalar.MatchString(n.Value):
		return "null"
	case boolScalar.MatchString(n.Value):
		return "boolean"
	case intScalar.MatchString(n.Value):
		return "integer"
	case floatScalar.MatchString(n.Value):
		return "number"
	}
	return "string"
}

// text gives the value of a string that is not empty, or says what is wrong.
func text(n *yaml.Node) (value, problem string) {
	if t := typeOf(n); t != "string" {
		return "", "must be a string, not " + t
	}
	if v := deref(n).Value; strings.TrimSpace(v) != "" {
		return v, ""
	}
	return "", "must not be empty"
}

// inOrder reports whether the keys that the profile defines come in its order.
func inOrder(keys, defined []string) bool {
	last := -1
	for _, k := range keys {
		if i := slices.Index(defined, k); i >= 0 {
			if i < last {
				return false
			}
			last = i
		}
	}
	return true
}
