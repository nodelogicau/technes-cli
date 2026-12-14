package validate

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	uuid7     = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seconds   = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
	standings = []string{"drafted", "trial", "standing", "retired"}
	actFields = []string{"id", "type", "skill", "standing", "policy", "source", "timestamp"}
	// sourceFields decide whose act it is, so a slip with one must not pass.
	sourceFields = []string{"author", "harness", "model"}
)

// An Act is one file under acts/. With a problem, it is not an act to the README.
type Act struct {
	File                           string // relative to the workspace, with slashes
	ID, Skill, Standing, Timestamp string
	Policy, Author, Harness, Model string

	// Decision says whether it is the person's decision.
	Decision bool
	// OtherFiles says that it is about other files than those at its path now.
	OtherFiles bool
	// Ignored says why it doesn't count towards a standing, if it doesn't.
	Ignored string

	ref      *ref
	problems []string
}

// Digest is the version digest the act names.
func (a *Act) Digest() string { return a.ref.digest }

// minted gives the instant an id carries, when it is an act's id.
func minted(id string) (time.Time, bool) {
	u, ok := strings.CutPrefix(id, "act_")
	if !ok || !uuid7.MatchString(u) {
		return time.Time{}, false
	}
	ms, err := strconv.ParseInt(u[:8]+u[9:13], 16, 64)
	return time.UnixMilli(ms).UTC(), err == nil
}

func shard(t time.Time) string { return t.Format("2006-01") }

// month counts months, so that two can be subtracted.
func month(t time.Time) int { return t.Year()*12 + int(t.Month()) }

// hidden says whether a file under acts/ or index/ is passed over.
func hidden(name string) bool { return strings.HasPrefix(name, ".") }

// acts reads every file under acts/. It also gives the files of each directory
// directly under it, for the index to be compared with.
func (c *checker) acts() ([]*Act, map[string][]string, error) {
	var acts []*Act
	files := map[string][]string{}
	if p := c.proposed; p != nil && p.File != "" {
		month := path.Base(path.Dir(p.File))
		files[month] = append(files[month], path.Base(p.File))
		acts = append(acts, c.act(p.File, p.Act))
	}
	if entries, err := c.list("acts"); err != nil || entries == nil {
		return acts, files, err
	}
	err := filepath.WalkDir(c.abs("acts"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if hidden(d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(c.root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if dir := path.Dir(rel); path.Dir(dir) == "acts" {
			files[path.Base(dir)] = append(files[path.Base(dir)], path.Base(rel))
		}
		if !d.Type().IsRegular() {
			c.breach(rel, secSharding, "is not a regular file")
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		acts = append(acts, c.act(rel, data))
		return nil
	})
	return acts, files, err
}

func (c *checker) act(file string, data []byte) *Act {
	a := &Act{File: file}
	in := func(section string) func(string, ...any) {
		return func(format string, args ...any) {
			problem := fmt.Sprintf(format, args...)
			a.problems = append(a.problems, problem)
			c.breach(file, section, "%s", problem)
		}
	}
	bad := in(secAct)
	m, err := parseMapping(data)
	if err != nil {
		bad("%v, so it can't be an act", err)
		return a
	}

	a.ID = stringField(m, "id", true, bad)
	if t, ok := minted(a.ID); ok {
		if want := path.Join("acts", shard(t), a.ID+".yaml"); want != file {
			in(secSharding)("is at %s, and its id puts it at %s", file, want)
		}
		if month(t)-month(c.now) >= 2 {
			in(secSharding)("its id was minted in %s, two or more months from now, which would seal the current month", shard(t))
		} else if t.After(c.now) {
			c.warn(file, secSharding, "its id was minted later than now, at %s", t.Format(time.RFC3339))
		}
	} else if a.ID != "" {
		in(secSharding)("id %q is not act_ followed by a lowercase UUID version 7", a.ID)
	}

	if t := stringField(m, "type", true, bad); t != "" && t != "act" {
		bad("type must be act, not %q", t)
	}
	a.Skill = stringField(m, "skill", true, bad)
	if r, ok := parseRef(a.Skill); ok {
		a.ref = &r
	} else if a.Skill != "" {
		in(secReferences)("skill: %q is not a version reference, <name>/v<n>/<name>@sha256:<64 lowercase hexadecimal digits>", a.Skill)
	}
	a.Standing = stringField(m, "standing", true, bad)
	if a.Standing != "" && !slices.Contains(standings, a.Standing) {
		bad("standing must be drafted, trial, standing or retired, not %q", a.Standing)
	}
	a.Policy = stringField(m, "policy", false, bad)

	if !m.has("source") {
		bad("source is missing")
	} else if source, err := asMapping(m.values["source"]); err != nil {
		bad("source %v", err)
	} else {
		a.Author = stringField(source, "author", false, bad)
		a.Harness = stringField(source, "harness", false, bad)
		a.Model = stringField(source, "model", false, bad)
		if !source.has("author") && !source.has("harness") {
			bad("source must have at least one of author and harness")
		} else if source.has("model") && !source.has("harness") {
			bad("source has a model and no harness, so it can't be told whose act it is")
		}
		for _, k := range source.keys {
			if !slices.Contains(sourceFields, k) {
				bad("source must have no key but author, harness and model, and it has %s", k)
			}
		}
	}
	for _, k := range m.keys {
		if slices.Contains(sourceFields, k) {
			bad("%s must be in source, not beside it", k)
		} else if !slices.Contains(actFields, k) {
			c.warn(file, secAct, "has a field the profile does not define, which is ignored: %s", k)
		}
	}

	a.Timestamp = stringField(m, "timestamp", true, bad)
	if a.Timestamp != "" {
		t, err := time.Parse(time.RFC3339, a.Timestamp)
		if err != nil || !seconds.MatchString(a.Timestamp) {
			bad("timestamp %q is not a time of the form 2026-12-08T09:14:37Z", a.Timestamp)
		} else if t.After(c.now.Add(24 * time.Hour)) {
			in(secSharding)("its timestamp is more than 24 hours later than now: %s", a.Timestamp)
		} else if t.After(c.now) {
			c.warn(file, secSharding, "its timestamp is later than now: %s", a.Timestamp)
		}
	}
	if !inOrder(m.keys, actFields) {
		c.warn(file, secAct, "the fields are not in the order of the table")
	}
	return a
}

// isDecision says whether an act is the person's decision.
func (a *Act) isDecision(person string) bool {
	return a.Policy != "" || a.Author == person && a.Harness == ""
}

// standing works out each version's current standing, and reports the acts that
// name no version here or that were not their author's to write.
func (c *checker) standing(acts []*Act, person string, byPath map[string]*Version) {
	// All timestamps that count have one form, so text order is time order.
	slices.SortStableFunc(acts, func(a, b *Act) int {
		return cmp.Or(cmp.Compare(a.Timestamp, b.Timestamp), cmp.Compare(a.ID, b.ID))
	})
	for _, a := range acts {
		if a.ref == nil {
			continue
		}
		a.Decision = len(a.problems) == 0 && a.isDecision(person)
		v := byPath[a.ref.skillPath()]
		reason := strings.Join(a.problems, "; ")
		if problem := c.resolve(*a.ref, byPath); problem != "" {
			c.breach(a.File, secReferences, "skill: %s", problem)
			if reason != "" {
				reason += "; "
			}
			reason += problem
			a.OtherFiles = true
		}
		a.Ignored = reason
		if v == nil {
			continue
		}
		if len(a.problems) == 0 {
			v.Acts = append(v.Acts, a)
		}
		if reason == "" {
			v.named = true
			reason = c.mayAct(a, person, v.Decision)
			a.Ignored = reason
		}
		if reason != "" {
			v.IgnoredActs = append(v.IgnoredActs, IgnoredAct{a.File, a.ID, reason})
			continue
		}
		if a.isDecision(person) {
			v.Decision = a
		}
		v.Latest = a
		v.Standing = &a.Standing
	}
}

// mayAct applies the rules for whose act it is, given the latest decision
// before this act, if there is one. An invalid act has no effect and can't be
// removed, so it is a warning.
func (c *checker) mayAct(a *Act, person string, decision *Act) string {
	if person == "" {
		return "the workspace names no person, so it can't be told whose act this is"
	}
	if a.isDecision(person) {
		return ""
	}
	var reason string
	switch {
	case decision != nil:
		reason = fmt.Sprintf("it follows the person's decision %s (%s), and only another decision may change that", decision.ID, decision.Standing)
		if a.Standing == "standing" {
			reason += "; and only the person's decision can make a version standing"
		}
	case a.Standing == "standing":
		reason = "only the person's decision can make a version standing: an act by the person with no harness, or one that names a policy"
	default:
		return ""
	}
	c.warn(a.File, secWhose, "invalid act: %s", reason)
	return reason
}
