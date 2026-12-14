package validate

import (
	"errors"
	"io/fs"
	"math/big"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

var versionDir = regexp.MustCompile(`^v[1-9][0-9]*$`)

// workspace checks the workspace at the root, and everything in it.
func (c *checker) workspace() error {
	person, err := c.marker()
	if err != nil {
		return err
	}
	c.person = person
	if err := c.skills(); err != nil {
		return err
	}
	if err := c.proposedVersion(); err != nil {
		return err
	}
	byPath := map[string]*Version{}
	for _, v := range c.report.Versions {
		byPath[v.Skill] = v
	}
	for _, v := range c.report.Versions {
		c.lineage(v, byPath)
	}
	acts, files, err := c.acts()
	if err != nil {
		return err
	}
	c.standing(acts, person, byPath)
	for _, v := range c.report.Versions {
		if !v.named && v.Digest != nil {
			c.warn(v.dir, secAct, "no act or later version names this version's digest, so a change to its files would not show")
		}
	}
	return c.index(acts, files)
}

// marker checks the workspace's own technes.yaml and gives its person.
func (c *checker) marker() (string, error) {
	const file = "technes.yaml"
	data, err := os.ReadFile(c.abs(file))
	if err != nil {
		return "", err
	}
	m, err := parseMapping(data)
	if err != nil {
		c.breach(file, secRoot, "%v", err)
		return "", nil
	}
	switch format, problem := text(m.values["format"]); {
	case !m.has("format"):
		c.breach(file, secRoot, "format is missing")
	case problem != "" || !profileValue.MatchString(format):
		c.breach(file, secRoot, "format must be of the form technes/<version>, such as %s", Profile)
	case format != Profile:
		return "", errors.New("no verdict: the workspace follows " + format + ", which this validator does not implement")
	}
	if !m.has("workspace") {
		c.breach(file, secRoot, "workspace is missing")
	} else if ws, err := asMapping(m.values["workspace"]); err != nil {
		c.breach(file, secRoot, "workspace %v", err)
	} else if id, problem := text(ws.values["id"]); problem != "" || !uuid7.MatchString(id) {
		c.breach(file, secRoot, "workspace.id must be a lowercase UUID version 7")
	}
	if !m.has("person") {
		c.breach(file, secRoot, "person is missing")
		return "", nil
	}
	person, problem := text(m.values["person"])
	if problem != "" {
		c.breach(file, secRoot, "person %s", problem)
	}
	return person, nil
}

// skills finds and checks every version under skills/.
func (c *checker) skills() error {
	names, err := c.list("skills")
	if err != nil {
		return err
	}
	for _, name := range names {
		dir := path.Join("skills", name.Name())
		if !name.IsDir() {
			if err := c.stray(dir); err != nil {
				return err
			}
			continue
		}
		numbers, err := c.list(dir)
		if err != nil {
			return err
		}
		for _, n := range numbers {
			numberDir := path.Join(dir, n.Name())
			if !n.IsDir() || !versionDir.MatchString(n.Name()) {
				if err := c.stray(numberDir); err != nil {
					return err
				}
				continue
			}
			inner, err := c.list(numberDir)
			if err != nil {
				return err
			}
			for _, e := range inner {
				rel := path.Join(numberDir, e.Name())
				if !e.IsDir() || e.Name() != name.Name() {
					if err := c.stray(rel); err != nil {
						return err
					}
					continue
				}
				v, err := c.skill(rel, name.Name(), true)
				if err != nil {
					return err
				}
				if v == nil {
					continue
				}
				v.Skill = path.Join(name.Name(), n.Name(), name.Name())
				v.number = n.Name()[1:]
				c.report.Versions = append(c.report.Versions, v)
			}
		}
	}
	return nil
}

// list reads a directory in the workspace; one that isn't there is empty.
func (c *checker) list(rel string) ([]fs.DirEntry, error) {
	entries, err := os.ReadDir(c.abs(rel))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return entries, err
}

// stray reports what is under skills/ and not in a version. A name that begins
// with a dot is passed over, unless it leads to a skill.
func (c *checker) stray(rel string) error {
	files, skill := false, false
	err := filepath.WalkDir(c.abs(rel), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		r, err := filepath.Rel(c.root, p)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(strings.Split(filepath.ToSlash(r), "/"), hidden) {
			files = true
		}
		if d.Name() == "SKILL.md" {
			skill = true
			c.breach(filepath.ToSlash(r), secVersions, "a version is kept at skills/<name>/v<n>/<name>/, and this skill is not")
		}
		return nil
	})
	if files && !skill {
		c.warn(rel, secVersions, "is not part of a version at skills/<name>/v<n>/<name>/")
	}
	return err
}

// lineage checks what a version supersedes against the workspace.
func (c *checker) lineage(v *Version, byPath map[string]*Version) {
	file := path.Join(v.dir, "technes.yaml")
	previous := ""
	if n, ok := new(big.Int).SetString(v.number, 10); ok && n.Cmp(big.NewInt(1)) > 0 {
		previous = n.Sub(n, big.NewInt(1)).String()
	}
	named := false // a version of its own skill, the right one or not
	for _, r := range v.refs {
		if r.name == v.name {
			named = true
			if previous == "" {
				c.breach(file, secRenaming, "a v1 can supersede versions of other skills only, and this names %s", r.skillPath())
			} else if r.number != previous {
				c.breach(file, secVersions, "v%s must supersede v%s of its own skill and no other, and this names v%s", v.number, previous, r.number)
			}
		}
		if problem := c.resolve(r, byPath); problem != "" {
			c.breach(file, secReferences, "supersedes: %s", problem)
		} else {
			byPath[r.skillPath()].named = true
		}
	}
	if p := byPath[v.name+"/v"+previous+"/"+v.name]; p != nil && len(v.AdaptedFrom) > 0 && slices.Equal(v.AdaptedFrom, p.AdaptedFrom) {
		c.warn(file, secElsewhere, "has the same adapted_from as v%s; a version that takes in nothing new doesn't repeat it", previous)
	}
	if previous != "" && !named && v.read {
		c.breach(file, secVersions, "v%s must supersede v%s of the same skill", v.number, previous)
	}
}

// resolve says what is wrong with a version reference in this workspace.
func (c *checker) resolve(r ref, byPath map[string]*Version) string {
	v := byPath[r.skillPath()]
	switch {
	case v == nil:
		return r.skillPath() + " is not in the workspace"
	case v.Digest == nil:
		return "the files at " + r.skillPath() + " can't be given a digest to compare"
	case *v.Digest != r.digest:
		return "the digest given for " + r.skillPath() + " is " + r.digest + ", and that of the files there is " + *v.Digest
	}
	return ""
}

// stringField reads a field that must be a string and not empty. It gives the
// empty string, and records a problem, when the field is there and is not.
func stringField(m mapping, key string, required bool, problem func(string, ...any)) string {
	if !m.has(key) {
		if required {
			problem("%s is missing", key)
		}
		return ""
	}
	s, p := text(m.values[key])
	if p != "" {
		problem("%s %s", key, p)
	}
	return s
}

func isList(n *yaml.Node) bool { n = deref(n); return n != nil && n.Kind == yaml.SequenceNode }

func sortedStrictly(s []string) bool {
	return slices.IsSorted(s) && len(slices.Compact(slices.Clone(s))) == len(s)
}
