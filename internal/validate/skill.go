package validate

import (
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

var (
	profileValue  = regexp.MustCompile(`^technes/(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	agentFields   = []string{"name", "description", "license", "compatibility", "metadata", "allowed-tools"}
	technesFields = []string{"rests_on", "drawn_from", "supersedes", "adapted_from"}
)

// skill checks the skill in the directory rel, which is called name. It gives no
// version for a skill in a workspace that doesn't declare the profile.
func (c *checker) skill(rel, name string, inWorkspace bool) (*Version, error) {
	v := &Version{Skill: name, dir: rel, name: name, IgnoredActs: []IgnoredAct{}, Supersedes: []string{}, AdaptedFrom: []string{}}
	d, problems, leftOut, err := digest(c.abs(rel))
	if err != nil {
		return nil, err
	}

	var declaration *yaml.Node
	skillFile := path.Join(rel, "SKILL.md")
	fm, readable, err := c.agentSkill(rel, name)
	if err != nil {
		return nil, err
	}
	if md, err := asMapping(fm.values["metadata"]); err == nil {
		declaration = md.values["technes"]
	}

	hasReasons, err := exists(c.abs(rel), "technes.yaml")
	if err != nil {
		return nil, err
	}
	reasons := path.Join(rel, "technes.yaml")
	switch value, _ := text(declaration); {
	case declaration == nil && !readable:
		// Whether it declares the profile isn't known, so check what is there.
	case declaration == nil && inWorkspace:
		c.breach(skillFile, secDeclaration, "every skill in a workspace must declare the profile in metadata.technes, and this one is not a version until it does")
		return nil, nil
	case declaration == nil:
		if hasReasons {
			c.warn(skillFile, secDeclaration, "has a technes.yaml but does not declare the profile, so it was checked as an ordinary Agent Skill")
		}
		if len(problems) == 0 {
			v.Digest = &d
		}
		return v, nil
	case !profileValue.MatchString(value):
		c.breach(skillFile, secDeclaration, "metadata.technes must be a string of the form technes/<version>, such as %q", Profile)
	case value != Profile && !inWorkspace:
		return nil, fmt.Errorf("no verdict: the skill declares %s, which this validator does not implement", value)
	case laterThanProfile(value):
		v.Profile = value
		c.breach(skillFile, secDeclaration, "declares %s, and a workspace that follows %s can't hold a later version; its reasons were not checked", value, Profile)
	case value != Profile:
		v.Profile = value
		c.warn(skillFile, secDeclaration, "declares %s, which this validator does not implement; its reasons were not checked", value)
	default:
		v.Profile = value
	}

	if len(problems) == 0 {
		v.Digest = &d
	}
	if v.Profile != "" && v.Profile != Profile {
		return v, nil
	}
	for _, p := range leftOut {
		c.warn(path.Join(rel, p), secReferences, "is not part of the version, and the digest leaves it out")
	}
	for _, p := range problems {
		c.breach(path.Join(rel, "."), secReferences, "a version can't be given a digest: %s", p)
	}
	if !hasReasons {
		if readable {
			c.breach(reasons, secTechnes, "the skill has no technes.yaml")
		}
		return v, nil
	}
	data, err := os.ReadFile(c.abs(reasons))
	if err != nil {
		return nil, err
	}
	m, err := parseMapping(data)
	if err != nil {
		c.breach(reasons, secTechnes, "%v", err)
		return v, nil
	}
	c.reasons(v, reasons, m, inWorkspace)
	return v, nil
}

// laterThanProfile compares a declared version with the one implemented, by its
// first integer and then its second. Neither has leading zeros.
func laterThanProfile(value string) bool {
	a, b := profileValue.FindStringSubmatch(value), profileValue.FindStringSubmatch(Profile)
	for i := 1; i <= 2; i++ {
		if c := cmp.Or(cmp.Compare(len(a[i]), len(b[i])), cmp.Compare(a[i], b[i])); c != 0 {
			return c > 0
		}
	}
	return false
}

// agentSkill checks SKILL.md against the Agent Skills specification and gives
// its frontmatter, with false when that can't be read.
func (c *checker) agentSkill(rel, dirName string) (mapping, bool, error) {
	file := path.Join(rel, "SKILL.md")
	bad := func(format string, args ...any) { c.breach(file, secAgentSkills, "Agent Skills: "+format, args...) }

	if ok, err := exists(c.abs(rel), "SKILL.md"); err != nil {
		return mapping{}, false, err
	} else if !ok {
		bad("the skill has no SKILL.md")
		return mapping{}, false, nil
	}
	data, err := os.ReadFile(c.abs(file))
	if err != nil {
		return mapping{}, false, err
	}
	front, err := frontmatter(string(data))
	if err != nil {
		bad("%v", err)
		return mapping{}, false, nil
	}
	m, err := parseMapping([]byte(front))
	if err != nil {
		bad("the frontmatter %v", err)
		return mapping{}, false, nil
	}

	for _, k := range m.keys {
		if !slices.Contains(agentFields, k) {
			c.warn(file, secAgentSkills, "Agent Skills: the frontmatter has a field the specification does not define: %s; skills-ref and some hosts refuse it", k)
		}
	}
	// A plain number is accepted as text: only metadata is said to hold strings.
	scalar := func(key string, max int) string {
		n := deref(m.values[key])
		if n == nil || n.Kind != yaml.ScalarNode || typeOf(n) == "null" || strings.TrimSpace(n.Value) == "" {
			bad("%s must be text that is not empty", key)
			return ""
		}
		if l := utf8.RuneCountInString(n.Value); max > 0 && l > max {
			bad("%s has %d characters, and may have %d", key, l, max)
		}
		return n.Value
	}
	for _, k := range []string{"name", "description"} {
		if !m.has(k) {
			bad("the frontmatter has no %s", k)
		}
	}
	if m.has("name") {
		if name := scalar("name", 64); name != "" {
			c.skillName(file, name, dirName)
		}
	}
	if m.has("description") {
		scalar("description", 1024)
	}
	if m.has("compatibility") {
		scalar("compatibility", 500)
	}
	for _, k := range []string{"license", "allowed-tools"} {
		if m.has(k) && deref(m.values[k]).Kind != yaml.ScalarNode {
			bad("%s must be text", k)
		}
	}
	if m.has("metadata") {
		md, err := asMapping(m.values["metadata"])
		if err != nil {
			bad("metadata %v", err)
		}
		for _, k := range md.keys {
			if t := typeOf(md.values[k]); t != "string" && k != "technes" {
				bad("metadata.%s must be a string, not %s", k, t)
			}
		}
	}
	return m, true, nil
}

func (c *checker) skillName(file, name, dirName string) {
	bad := func(format string, args ...any) { c.breach(file, secAgentSkills, "Agent Skills: "+format, args...) }
	ascii := true
	for _, r := range name {
		switch {
		case r == '-' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
		case r > unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsNumber(r)) && unicode.ToLower(r) == r:
			ascii = false
		default:
			bad("name may hold only lowercase letters, digits and hyphens: %q", name)
			return
		}
	}
	if !ascii {
		c.warn(file, secAgentSkills, "Agent Skills: name %q has letters or digits outside a-z and 0-9, which the specification lists and its reference validator goes beyond", name)
	}
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") || strings.Contains(name, "--") {
		bad("name must not start or end with a hyphen, or have two together: %q", name)
	}
	if name != dirName {
		bad("name %q is not the name of its directory, %q", name, dirName)
	}
}

// frontmatter gives the text between a first line of --- and the next.
func frontmatter(s string) (string, error) {
	lines := strings.SplitAfter(s, "\n")
	fence := func(l string) bool { return strings.TrimRight(l, " \t\r\n") == "---" }
	if !fence(lines[0]) {
		return "", errors.New("SKILL.md must start with frontmatter (---)")
	}
	for i, l := range lines[1:] {
		if fence(l) {
			return strings.Join(lines[1:i+1], ""), nil
		}
	}
	return "", errors.New("the frontmatter is not closed with ---")
}

// reasons checks a skill's technes.yaml.
func (c *checker) reasons(v *Version, file string, m mapping, inWorkspace bool) {
	v.read = true
	if m.has("workspace") {
		c.breach(file, secTechnes, "a skill's technes.yaml must not have a workspace key")
	}
	if m.has("standing") {
		c.breach(file, secTechnes, "a skill's technes.yaml must not have a standing key")
	}
	for _, field := range []string{"rests_on", "drawn_from"} {
		switch n := deref(m.values[field]); {
		case n == nil:
			c.breach(file, secTechnes, "%s is missing; write [] when there are none", field)
		case n.Kind != yaml.SequenceNode:
			c.breach(file, secTechnes, "%s must be a list, not %s", field, typeOf(n))
		default:
			if entries := c.entries(file, secTechnes, field, n); field == "rests_on" {
				v.RestsOn = entries
			} else {
				v.DrawnFrom = entries
			}
		}
	}
	if !inOrder(m.keys, technesFields) {
		c.warn(file, secTechnes, "the fields are not in the order of the table")
	}
	if m.has("supersedes") {
		v.Supersedes = c.oneOrMore(file, secRenaming, "supersedes", m.values["supersedes"])
		c.supersedes(v, file, inWorkspace)
	}
	if m.has("adapted_from") {
		v.AdaptedFrom = c.oneOrMore(file, secElsewhere, "adapted_from", m.values["adapted_from"])
		for _, s := range v.AdaptedFrom {
			if slices.Contains(v.Supersedes, s) {
				c.warn(file, secElsewhere, "the same version is in supersedes and in adapted_from, which is for a skill this one does not replace")
			}
		}
	}
}

// entries checks that a list holds strings that are not empty, and gives them.
func (c *checker) entries(file, section, field string, n *yaml.Node) []string {
	out := []string{}
	for i, e := range n.Content {
		s, problem := text(e)
		if problem != "" {
			c.breach(file, section, "entry %d of %s %s", i+1, field, problem)
			continue
		}
		// supersedes has a stricter rule of its own.
		if field != "supersedes" && slices.Contains(out, s) {
			c.warn(file, section, "entry %d of %s is there more than once", i+1, field)
		}
		if grantsAccess(s) {
			c.warn(file, secTechnes, "entry %d of %s looks as if it grants access to what it names", i+1, field)
		}
		out = append(out, s)
	}
	return out
}

// oneOrMore reads a field that is a string for one entry and a list for more.
func (c *checker) oneOrMore(file, section, field string, n *yaml.Node) []string {
	n = deref(n)
	if n.Kind == yaml.SequenceNode {
		if len(n.Content) < 2 {
			c.breach(file, section, "%s must be a list only when it has two or more entries", field)
		}
		return c.entries(file, section, field, n)
	}
	s, problem := text(n)
	if problem != "" {
		c.breach(file, section, "%s %s", field, problem)
		return []string{}
	}
	if grantsAccess(s) {
		c.warn(file, secTechnes, "%s looks as if it grants access to what it names", field)
	}
	return []string{s}
}

// accessParameters are names commonly given to a token or a signature in a URL.
var accessParameters = []string{"access_token", "api_key", "apikey", "auth", "sig", "signature", "token", "x-amz-signature", "x-goog-signature"}

// grantsAccess guesses whether a reference opens what it names. Whoever warns
// about one must not print it.
func grantsAccess(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return false
	}
	if password, ok := u.User.Password(); ok && password != "" {
		return true
	}
	for name := range u.Query() {
		if slices.Contains(accessParameters, strings.ToLower(name)) {
			return true
		}
	}
	return false
}

// supersedes checks what can be told of the field without a workspace.
func (c *checker) supersedes(v *Version, file string, inWorkspace bool) {
	seen := map[string]bool{}
	for _, s := range v.Supersedes {
		r, ok := parseRef(s)
		if !ok {
			c.breach(file, secReferences, "supersedes: %q is not a version reference, <name>/v<n>/<name>@sha256:<64 lowercase hexadecimal digits>", s)
			continue
		}
		if seen[r.name] {
			c.breach(file, secRenaming, "supersedes names more than one version of %s, or one version twice", r.name)
		}
		seen[r.name] = true
		v.refs = append(v.refs, r)
		if !inWorkspace {
			c.warn(file, secReferences, "supersedes: %s is unresolved: the skill was checked outside a workspace", r.skillPath())
		}
	}
	if !slices.IsSortedFunc(v.refs, func(a, b ref) int {
		if own := a.name == v.name; own != (b.name == v.name) {
			if own {
				return -1
			}
			return 1
		}
		return strings.Compare(a.skillPath(), b.skillPath())
	}) {
		c.warn(file, secRenaming, "supersedes should put the version's own predecessor first, then the others by skill path")
	}
}
