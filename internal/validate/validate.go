// Package validate checks skills and workspaces against the technes profile.
//
// It reads files and changes none.
package validate

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Profile is the version of the profile this package implements.
const Profile = "technes/0.1"

// The two levels of a finding.
const (
	Breach  = "breach"
	Warning = "warning"
)

// The README's sections, as findings name them.
const (
	secAgentSkills = "The Skill"
	secDeclaration = "Declaration"
	secTechnes     = "technes.yaml"
	secVersions    = "Versions"
	secRenaming    = "Renaming, merging and splitting"
	secElsewhere   = "Skills from elsewhere"
	secReferences  = "Version references"
	secStanding    = "Standing"
	secAct         = "ACT"
	secWhose       = "Whose act it is"
	secRoot        = "technes.yaml at the workspace root"
	secSharding    = "Sharding"
	secIndex       = "index.yaml"
)

// A Finding is one breach or warning.
type Finding struct {
	Level   string `json:"level"`
	File    string `json:"file"` // relative to the path that was checked
	Section string `json:"section"`
	Message string `json:"message"`
}

// An IgnoredAct is an act that does not count towards a version's standing.
type IgnoredAct struct {
	File   string `json:"file"`
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// A Version is what the files say about one version.
type Version struct {
	Skill       string       `json:"skill"`   // the skill path, or the name outside a workspace
	Profile     string       `json:"profile"` // as declared; empty when it is not
	Digest      *string      `json:"digest"`
	Standing    *string      `json:"standing"`
	IgnoredActs []IgnoredAct `json:"ignored_acts"`
	Supersedes  []string     `json:"supersedes"`
	AdaptedFrom []string     `json:"adapted_from"`

	// The rest is for the other packages, and is not in the report.
	RestsOn   []string `json:"-"`
	DrawnFrom []string `json:"-"`
	Acts      []*Act   `json:"-"` // every act that names its path, in order
	Latest    *Act     `json:"-"` // the act that gave its standing
	Decision  *Act     `json:"-"` // the person's latest decision about it

	dir    string // relative to the checked path, with slashes
	name   string
	number string
	refs   []ref // the well-formed entries of supersedes
	read   bool  // its technes.yaml could be read
	named  bool  // an act or another version names its digest
}

// A Report is the result of checking one path.
type Report struct {
	Path     string     `json:"path"`
	Kind     string     `json:"kind"` // "skill" or "workspace"
	Valid    bool       `json:"valid"`
	Findings []Finding  `json:"findings"`
	Versions []*Version `json:"versions"`
}

type checker struct {
	root   string
	now    time.Time
	report *Report

	person   string
	known    *Index
	proposed *Proposed
}

func (c *checker) add(level, file, section, format string, args ...any) {
	c.report.Findings = append(c.report.Findings, Finding{level, file, section, fmt.Sprintf(format, args...)})
}

func (c *checker) breach(file, section, format string, args ...any) {
	c.add(Breach, file, section, format, args...)
}

func (c *checker) warn(file, section, format string, args ...any) {
	c.add(Warning, file, section, format, args...)
}

func (c *checker) abs(rel string) string {
	if p := c.proposed; p != nil && p.Dir != "" {
		if rest, ok := strings.CutPrefix(rel+"/", "skills/"+p.Skill+"/"); ok {
			return filepath.Join(p.Dir, filepath.FromSlash(rest))
		}
	}
	return filepath.Join(c.root, filepath.FromSlash(rel))
}

// Path checks the skill or workspace at path, taking now as the current time.
// An error means that no verdict was reached.
func Path(path string, now time.Time) (*Report, error) {
	root, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	c := newChecker(root, path, now)
	c.report.Kind, err = kindOf(entries)
	if err != nil {
		return nil, err
	}
	if c.report.Kind == "workspace" {
		err = c.workspace()
	} else {
		var v *Version
		if v, err = c.skill("", filepath.Base(root), false); err == nil {
			c.report.Versions = append(c.report.Versions, v)
		}
	}
	if err != nil {
		return nil, err
	}
	c.finish()
	return c.report, nil
}

func newChecker(root, path string, now time.Time) *checker {
	return &checker{root: root, now: now.UTC(), report: &Report{Path: path, Findings: []Finding{}, Versions: []*Version{}}}
}

func (c *checker) finish() {
	slices.SortStableFunc(c.report.Findings, func(a, b Finding) int { return cmp.Compare(a.File, b.File) })
	c.report.Valid = !slices.ContainsFunc(c.report.Findings, func(f Finding) bool { return f.Level == Breach })
}

// kindOf tells a skill from a workspace by its SKILL.md, and not by the keys of
// its technes.yaml, which may be at fault.
func kindOf(entries []fs.DirEntry) (string, error) {
	has := map[string]bool{}
	for _, e := range entries {
		has[e.Name()] = true
	}
	if has["SKILL.md"] {
		return "skill", nil
	}
	if !has["technes.yaml"] {
		return "", errors.New("neither a skill nor a workspace: no SKILL.md or technes.yaml")
	}
	return "workspace", nil
}

// exists reports whether a directory holds an entry of exactly this name,
// which a file system that ignores case would not say if asked to open it.
func exists(dir, name string) (bool, error) {
	entries, err := os.ReadDir(dir)
	return slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == name }), err
}
