package validate

import (
	"cmp"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// A Workspace is a workspace as the validator reads it. The other verbs work
// from this, so none of them can give a standing that the validator wouldn't.
type Workspace struct {
	Root     string
	Person   string
	Report   *Report
	Versions []*Version // by name and then number
	Index    *Index
}

// Proposed is a version, an act or both that are not in place yet. They are
// read as if they were, so that a writer can check them first.
type Proposed struct {
	Skill string // the skill path of the version
	Dir   string // where its files are now; empty when the version is in place
	File  string // where the act will be, relative to the workspace
	Act   []byte
}

// Open reads a workspace, with what is proposed for it if that isn't nil.
func Open(root string, now time.Time, proposed *Proposed) (*Workspace, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	c := newChecker(root, root, now)
	c.report.Kind = "workspace"
	c.proposed = proposed
	if err := c.workspace(); err != nil {
		return nil, err
	}
	if c.person == "" {
		return nil, errors.New("the workspace's technes.yaml names no person that can be read; run technes validate")
	}
	c.finish()
	w := &Workspace{Root: root, Person: c.person, Report: c.report, Versions: slices.Clone(c.report.Versions), Index: c.known}
	slices.SortFunc(w.Versions, func(a, b *Version) int {
		return cmp.Or(strings.Compare(a.name, b.name), compareNumbers(a.number, b.number))
	})
	return w, nil
}

// proposedVersion adds the proposed version to those found under skills/.
func (c *checker) proposedVersion() error {
	p := c.proposed
	if p == nil || p.Dir == "" {
		return nil
	}
	name, rest, _ := strings.Cut(p.Skill, "/")
	number, _, _ := strings.Cut(strings.TrimPrefix(rest, "v"), "/")
	v, err := c.skill("skills/"+p.Skill, name, true)
	if err != nil || v == nil {
		return err
	}
	v.Skill, v.number = p.Skill, number
	c.report.Versions = append(c.report.Versions, v)
	return nil
}

// compareNumbers compares two positive integers without leading zeros.
func compareNumbers(a, b string) int {
	return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
}

// Find gives the version at <name>/v<n> or <name>/v<n>/<name>, or nil.
func (w *Workspace) Find(version string) *Version {
	for _, v := range w.Versions {
		if version == v.Skill || version == v.Short() {
			return v
		}
	}
	return nil
}

// Skill gives the versions of one skill, the lowest number first.
func (w *Workspace) Skill(name string) []*Version {
	return slices.DeleteFunc(slices.Clone(w.Versions), func(v *Version) bool { return v.name != name })
}

// Names gives the name of every skill that has a version.
func (w *Workspace) Names() []string {
	var names []string
	for _, v := range w.Versions {
		names = append(names, v.name)
	}
	return slices.Compact(names)
}

// Dir is where a version's files are.
func (w *Workspace) Dir(v *Version) string { return filepath.Join(w.Root, filepath.FromSlash(v.dir)) }

// Name is the skill's name.
func (v *Version) Name() string { return v.name }

// Number is the version's number, or 0 for one too large to hold.
func (v *Version) Number() int { n, _ := strconv.Atoi(v.number); return n }

// Short is the skill path without its last segment, which repeats the first.
func (v *Version) Short() string { return v.name + "/v" + v.number }

// Is says whether the version has this standing.
func (v *Version) Is(standing string) bool { return v.Standing != nil && *v.Standing == standing }

// Changed says whether there are acts about the version, and every one is about
// other files than those that are there now.
func (v *Version) Changed() bool {
	return len(v.Acts) > 0 && !slices.ContainsFunc(v.Acts, func(a *Act) bool { return !a.OtherFiles })
}

// Predecessors gives each version this one supersedes, or what is wrong with
// the reference to it.
func (w *Workspace) Predecessors(v *Version) []Predecessor {
	out := []Predecessor{}
	for _, r := range v.refs {
		p := Predecessor{Ref: r.skillPath() + "@" + r.digest}
		switch found := w.Find(r.skillPath()); {
		case found == nil:
			p.Problem = "it is not in the workspace"
		case found.Digest == nil || *found.Digest != r.digest:
			p.Problem = "the files there now are not those that were superseded"
		default:
			p.Version = found
		}
		out = append(out, p)
	}
	return out
}

// A Predecessor is one entry of a supersedes. It has a version or a problem.
type Predecessor struct {
	Ref     string
	Version *Version
	Problem string
}

// Frontmatter gives the frontmatter of a SKILL.md as plain values, with the
// types the YAML 1.2 core schema gives them: a date is a string.
func Frontmatter(data []byte) (map[string]any, error) {
	front, err := frontmatter(string(data))
	if err != nil {
		return nil, err
	}
	m, err := parseMapping([]byte(front))
	if err != nil {
		return nil, errors.New("the frontmatter " + err.Error())
	}
	return plainMap(m), nil
}

func plainMap(m mapping) map[string]any {
	out := map[string]any{}
	for _, k := range m.keys {
		out[k] = plain(m.values[k])
	}
	return out
}

func plain(n *yaml.Node) any {
	n = deref(n)
	switch typeOf(n) {
	case "mapping":
		m, err := asMapping(n)
		if err != nil {
			return nil
		}
		return plainMap(m)
	case "list":
		out := []any{}
		for _, e := range n.Content {
			out = append(out, plain(e))
		}
		return out
	case "null":
		return nil
	case "boolean":
		return strings.EqualFold(n.Value, "true")
	case "integer":
		base := 10 // a leading zero doesn't make a number octal
		if strings.HasPrefix(n.Value, "0x") || strings.HasPrefix(n.Value, "0o") {
			base = 0
		}
		if i, err := strconv.ParseInt(n.Value, base, 64); err == nil {
			return i
		}
	case "number":
		if f, err := strconv.ParseFloat(n.Value, 64); err == nil && !strings.ContainsAny(n.Value, "nN") {
			return f
		}
	}
	return n.Value
}

// IsPlainString says whether text written in YAML without quotes is read back
// as that string by the core schema. It looks at the type, not the syntax.
func IsPlainString(s string) bool {
	return typeOf(&yaml.Node{Kind: yaml.ScalarNode, Value: s}) == "string"
}

// MintedAt gives the instant an act's id carries.
func MintedAt(id string) (time.Time, bool) { return minted(id) }

// GrantsAccess guesses whether a reference opens what it names.
func GrantsAccess(s string) bool { return grantsAccess(s) }

// ValidName says whether a name may be a skill's, and so a directory's.
func ValidName(name string) bool {
	c := &checker{report: &Report{}}
	c.skillName("", name, name)
	return !slices.ContainsFunc(c.report.Findings, func(f Finding) bool { return f.Level == Breach })
}
