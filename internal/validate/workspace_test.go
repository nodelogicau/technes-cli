package validate

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const zeros = "@sha256:0000000000000000000000000000000000000000000000000000000000000000"

func TestMarker(t *testing.T) {
	const id = "workspace:\n  id: 01a22f1d-9fcb-7f2a-9944-c9c3269e0d37\n"
	for _, c := range []struct{ name, yaml, breach string }{
		{"good", "format: technes/0.1\n" + id + "person: me\n", ""},
		{"unknown keys", "format: technes/0.1\ncolour: blue\n" + id + "person: me\n", ""},
		{"no format", id + "person: me\n", "format is missing"},
		{"bad format", "format: 0.1\n" + id + "person: me\n", "format must be"},
		{"no workspace", "format: technes/0.1\nperson: me\n", "workspace is missing"},
		{"workspace text", "format: technes/0.1\nworkspace: a\nperson: me\n", "workspace is not a mapping"},
		{"no id", "format: technes/0.1\nworkspace: {}\nperson: me\n", "workspace.id"},
		{"version 4 id", "format: technes/0.1\nworkspace: {id: 01a22f1d-9fcb-4f2a-9944-c9c3269e0d37}\nperson: me\n", "workspace.id"},
		{"no person", "format: technes/0.1\n" + id, "person is missing"},
		{"empty person", "format: technes/0.1\n" + id + "person: ''\n", "person must not be empty"},
		{"person a list", "format: technes/0.1\n" + id + "person: [me]\n", "person must be a string"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := check(t, tree{"technes.yaml": c.yaml}.write(t))
			if r.Kind != "workspace" {
				t.Fatal(r.Kind)
			}
			if c.breach == "" {
				only(t, r, Breach)
			} else {
				only(t, r, Breach, "technes.yaml [technes.yaml at the workspace root]", c.breach)
			}
		})
	}
}

func TestCannotRun(t *testing.T) {
	for name, f := range map[string]tree{
		"not implement": {"technes.yaml": strings.Replace(readme(t, "workspace.yaml"), "0.1", "0.2", 1)},
		"neither":       {"README.md": "hello"},
		"neither a":     {"skills/a/v1/a/SKILL.md": skillMD("a")},
	} {
		if _, err := Path(f.write(t), now); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if _, err := Path(filepath.Join(t.TempDir(), "gone"), now); err == nil {
		t.Error("a missing path gave no error")
	}
}

func TestLayout(t *testing.T) {
	f := workspace(t)
	f.put("a", 1, empty)
	f["skills/flat/SKILL.md"] = skillMD("flat")
	f["skills/a/v02/a/SKILL.md"] = skillMD("a")
	f["skills/a/v1/b/SKILL.md"] = skillMD("b")
	f["skills/README.md"] = "hello"
	f["skills/a/v1/notes.txt"] = "hello"
	r := check(t, f.write(t))
	if n := len(list(r, Breach)); n != 3 {
		t.Errorf("%d breaches: %v", n, list(r, Breach))
	}
	for _, p := range []string{"skills/flat/SKILL.md", "skills/a/v02/a/SKILL.md", "skills/a/v1/b/SKILL.md"} {
		has(t, r, Breach, p+" [Versions]")
	}
	has(t, r, Warning, "skills/README.md [Versions]")
	has(t, r, Warning, "skills/a/v1/notes.txt [Versions]")
	if len(r.Versions) != 1 {
		t.Errorf("%d versions", len(r.Versions))
	}
}

func TestUndeclaredInWorkspace(t *testing.T) {
	f := workspace(t)
	f.put("a", 1, empty)
	f["skills/a/v1/a/SKILL.md"] = "---\nname: a\ndescription: A.\n---\n"
	only(t, check(t, f.write(t)), Breach, "skills/a/v1/a/SKILL.md [Declaration]", "must declare")
}

func TestSupersedes(t *testing.T) {
	type put struct {
		name string
		n    int
		refs func(refs map[string]string) string
	}
	none := func(map[string]string) string { return "" }
	to := func(names ...string) func(map[string]string) string {
		return func(refs map[string]string) string {
			if len(names) == 1 {
				return "supersedes: " + refs[names[0]] + "\n"
			}
			out := "supersedes:\n"
			for _, n := range names {
				out += "  - " + refs[n] + "\n"
			}
			return out
		}
	}
	for _, c := range []struct {
		name   string
		puts   []put
		breach []string
	}{
		{"chain", []put{{"a", 1, none}, {"a", 2, to("a1")}, {"a", 3, to("a2")}}, nil},
		{"rename", []put{{"a", 1, none}, {"b", 1, to("a1")}}, nil},
		{"rename undone", []put{{"a", 1, none}, {"b", 1, to("a1")}, {"a", 2, to("a1", "b1")}}, nil},
		{"merge to new", []put{{"a", 1, none}, {"b", 1, none}, {"c", 1, to("a1", "b1")}}, nil},
		{"split", []put{{"a", 1, none}, {"b", 1, to("a1")}, {"c", 1, to("a1")}}, nil},
		{"no predecessor named", []put{{"a", 1, none}, {"a", 2, none}}, []string{"a/v2/a", "must supersede v1"}},
		{"only another skill", []put{{"a", 1, none}, {"b", 1, none}, {"a", 2, to("b1")}}, []string{"a/v2/a", "must supersede v1"}},
		{"gap", []put{{"a", 1, none}, {"a", 3, none}}, []string{"a/v3/a", "must supersede v2"}},
		{"starts at v2", []put{{"a", 2, none}}, []string{"a/v2/a", "must supersede v1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, refs := workspace(t), map[string]string{}
			for _, p := range c.puts {
				refs[p.name+string(rune('0'+p.n))] = f.put(p.name, p.n, empty+p.refs(refs))
			}
			only(t, check(t, f.write(t)), Breach, c.breach...)
		})
	}

	f := workspace(t)
	a1 := f.put("a", 1, empty)
	a2 := f.put("a", 2, empty+"supersedes: "+a1+"\n")
	f.put("a", 3, empty+"supersedes: "+a1+"\n")
	f.put("b", 1, empty+"supersedes: b/v2/b"+zeros+"\n")
	f.put("c", 1, empty+"supersedes: gone/v1/gone"+zeros+"\n")
	f.put("d", 1, empty+"supersedes: a/v2/a"+zeros+"\n")
	f.put("e", 1, empty+"adapted_from: gone/v1/gone"+zeros+"\n") // opaque
	r := check(t, f.write(t))
	has(t, r, Breach, "a/v3/a", "no other, and this names v1")
	has(t, r, Breach, "b/v1/b", "other skills only")
	has(t, r, Breach, "c/v1/c", "gone/v1/gone is not in the workspace")
	has(t, r, Breach, "d/v1/d/technes.yaml [Version references]", strings.Split(a2, "@")[1])
	if n := len(list(r, Breach)); n != 5 { // b's reference is also missing
		t.Errorf("%d breaches: %v", n, list(r, Breach))
	}
}

func TestRepeatedAdaptedFrom(t *testing.T) {
	f := workspace(t)
	a1 := f.put("a", 1, empty+"adapted_from: https://example.com/a\n")
	f.put("a", 2, empty+"supersedes: "+a1+"\nadapted_from: https://example.com/a\n")
	r := check(t, f.write(t))
	only(t, r, Breach)
	has(t, r, Warning, "a/v2/a", "Skills from elsewhere", "same adapted_from")
}

func TestActFields(t *testing.T) {
	const at = "2026-12-05T10:00:00Z"
	for _, c := range []struct{ name, old, new, breach string }{
		{"good", "", "", ""},
		{"unknown field", "type: act", "type: act\ncolour: blue", ""},
		{"unknown source", "  author:", "  colour: blue\n  author:", "no key but author, harness and model, and it has colour"},
		{"capital harness", "  harness:", "  Harness:", "it has Harness"},
		{"author outside source", "type: act", "type: act\nauthor: me", "author must be in source"},
		{"blank harness", "harness: claude", "harness: ' '", "harness must not be empty"},
		{"leap second", "timestamp: " + at, "timestamp: 2016-12-31T23:59:60Z", "of the form"},
		{"nested key twice", "type: act", "type: act\nnote: [{a: 1, a: 2}]", "twice"},
		{"source key twice", "  author:", "  harness: other\n  author:", "twice"},
		{"wrong type", "type: act", "type: note", "type must be act"},
		{"no type", "type: act\n", "", "type is missing"},
		{"wrong standing", "standing: trial", "standing: adopted", "standing must be drafted"},
		{"no standing", "standing: trial\n", "", "standing is missing"},
		{"no skill", "skill:", "skil:", "skill is missing"},
		{"bad reference", "skill: a/v1/a@", "skill: a/v1@", "not a version reference"},
		{"empty policy", "source:", "policy: ''\nsource:", "policy must not be empty"},
		{"no source", "source:", "sauce:", "source is missing"},
		{"nobody", "  author: " + person + "\n  harness: claude", "  model: x", "at least one of author and harness"},
		{"empty harness", "harness: claude", "harness:", "harness must be a string, not null"},
		{"number model", "harness: claude", "harness: claude\n  model: 5", "model must be a string, not integer"},
		{"no timestamp", "timestamp: " + at + "\n", "", "timestamp is missing"},
		{"offset", at, "2026-12-05T10:00:00+00:00", "of the form"},
		{"fraction", at, "2026-12-05T10:00:00.5Z", "of the form"},
		{"lowercase", at, "2026-12-05t10:00:00z", "of the form"},
		{"no such day", at, "2026-11-31T10:00:00Z", "of the form"},
		{"date only", at, "2026-12-05", "of the form"},
		{"no id", "id:", "di:", "id is missing"},
		{"version 4", "-7000-", "-4000-", "UUID version 7"},
		{"no prefix", "id: act_", "id: ", "UUID version 7"},
		{"not YAML", "type: act", "type: [", "can't be an act"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := workspace(t)
			p := f.act(at, 1, f.put("a", 1, empty), "trial", byHarness, "")
			if c.old != "" && !strings.Contains(f[p], c.old) {
				t.Fatal("nothing to replace")
			}
			f[p] = strings.Replace(f[p], c.old, c.new, 1)
			r := check(t, f.write(t))
			if c.breach == "" {
				only(t, r, Breach)
				wantStanding(t, r.Versions[0], "trial")
				return
			}
			only(t, r, Breach, p, c.breach)
			wantStanding(t, r.Versions[0], "")
		})
	}
}

func TestActPlace(t *testing.T) {
	f := workspace(t)
	ref := f.put("a", 1, empty)
	p := f.act("2026-12-05T10:00:00Z", 1, ref, "trial", byHarness, "")
	wrong := strings.Replace(p, "2026-12", "2026-11", 1)
	f[wrong] = f[p]
	delete(f, p)
	r := check(t, f.write(t))
	only(t, r, Breach, "[Sharding]", p, wrong)
	if got := r.Versions[0].IgnoredActs; len(got) != 1 || got[0].File != wrong {
		t.Errorf("ignored %v", got)
	}
	f = workspace(t)
	f["acts/.gitkeep"], f["acts/2026-12/.DS_Store"], f["acts/.cache/act_1.yaml"] = "", "x", "x"
	only(t, check(t, f.write(t)), Breach)
	f["acts/README.md"] = "hello"
	only(t, check(t, f.write(t)), Breach, "acts/README.md")
}

func TestActReference(t *testing.T) {
	f := workspace(t)
	ref := f.put("a", 1, empty)
	mine := f.act("2026-12-05T10:00:00Z", 1, ref, "standing", byPerson, "")
	f["skills/a/v1/a/SKILL.md"] += "One more step.\n"
	r := check(t, f.write(t))
	only(t, r, Breach, mine+" [Version references]", "the digest given for a/v1/a")
	wantStanding(t, r.Versions[0], "")
	if len(r.Versions[0].IgnoredActs) != 1 {
		t.Error("the act is not listed")
	}
	f = workspace(t)
	gone := f.act("2026-12-05T10:00:00Z", 1, "a/v1/a"+zeros, "trial", byHarness, "")
	only(t, check(t, f.write(t)), Breach, gone, "not in the workspace")
}

func TestWhoseAct(t *testing.T) {
	type step struct{ at, standing, source, policy string }
	for _, c := range []struct {
		name  string
		steps []step
		want  string
		bad   []int // the steps that are invalid
		names int   // the decision the report names, when there is a bad step after one
	}{
		{"person", []step{{"01", "standing", byPerson, ""}}, "standing", nil, -1},
		{"harness", []step{{"01", "drafted", byHarness, ""}, {"02", "trial", byHarness, ""}, {"03", "retired", byHarness, ""}}, "retired", nil, -1},
		{"harness makes standing", []step{{"01", "trial", byHarness, ""}, {"02", "standing", byHarness, ""}}, "trial", []int{1}, -1},
		{"colleague makes standing", []step{{"01", "standing", byOther, ""}}, "", []int{0}, -1},
		{"colleague tries", []step{{"01", "trial", byOther, ""}}, "trial", nil, -1},
		{"policy", []step{{"01", "standing", byHarness, "p"}}, "standing", nil, -1},
		{"colleague under policy", []step{{"01", "standing", byOther, "p"}}, "standing", nil, -1},
		{"harness retires", []step{{"01", "standing", byPerson, ""}, {"02", "retired", byHarness, ""}}, "standing", []int{1}, 0},
		{"harness revives", []step{{"01", "retired", byPerson, ""}, {"02", "trial", byHarness, ""}}, "retired", []int{1}, 0},
		{"a decision to draft binds", []step{{"01", "drafted", byPerson, ""}, {"02", "trial", byHarness, ""}}, "drafted", []int{1}, 0},
		{"a policy binds too", []step{{"01", "trial", byHarness, "p"}, {"02", "retired", byHarness, ""}}, "trial", []int{1}, 0},
		{"policy retires", []step{{"01", "standing", byPerson, ""}, {"02", "retired", byHarness, "p"}}, "retired", nil, -1},
		{"the latest is named", []step{{"01", "trial", byPerson, ""}, {"02", "standing", byPerson, ""}, {"03", "retired", byHarness, ""}}, "standing", []int{2}, 1},
		{"before the decision", []step{{"02", "standing", byPerson, ""}, {"01", "trial", byHarness, ""}}, "standing", nil, -1},
		{"an invalid act binds nobody", []step{{"01", "standing", byHarness, ""}, {"02", "trial", byHarness, ""}}, "trial", []int{0}, -1},
		{"ties go by id", []step{{"01", "trial", byPerson, ""}, {"01", "standing", byPerson, ""}}, "standing", nil, -1},
		{"person again", []step{{"01", "retired", byPerson, ""}, {"02", "standing", byPerson, ""}}, "standing", nil, -1},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := workspace(t)
			ref := f.put("a", 1, empty)
			var files []string
			for i, s := range c.steps {
				files = append(files, f.act("2026-12-"+s.at+"T10:00:00Z", i, ref, s.standing, s.source, s.policy))
			}
			r := check(t, f.write(t))
			v := r.Versions[0]
			wantStanding(t, v, c.want)
			only(t, r, Breach)
			if got := len(invalid(r)); got != len(c.bad) || got != len(v.IgnoredActs) {
				t.Errorf("invalid %v, ignored %v", invalid(r), v.IgnoredActs)
			}
			for _, i := range c.bad {
				parts := []string{files[i] + " [Whose act it is]"}
				if c.names >= 0 {
					parts = append(parts, strings.TrimSuffix(filepath.Base(files[c.names]), ".yaml"))
				}
				has(t, r, Warning, parts...)
				if !slices.ContainsFunc(v.IgnoredActs, func(a IgnoredAct) bool { return a.File == files[i] }) {
					t.Errorf("%s is not listed as ignored", files[i])
				}
			}
		})
	}
}

// Each version's standing is its own: superseding passes nothing on.
func TestStandingIsTheVersions(t *testing.T) {
	f := workspace(t)
	a1 := f.put("a", 1, empty)
	f.act("2026-12-05T10:00:00Z", 1, a1, "standing", byPerson, "")
	a2 := f.put("a", 2, empty+"supersedes: "+a1+"\n")
	f.act("2026-12-06T10:00:00Z", 2, a2, "trial", byHarness, "")
	r := check(t, f.write(t))
	only(t, r, Breach)
	wantStanding(t, version(t, r, "a/v1/a"), "standing")
	wantStanding(t, version(t, r, "a/v2/a"), "trial")
}

func TestClock(t *testing.T) { // now is 2026-12-13
	const good = "2026-12-13T00:00:00Z"
	for _, c := range []struct{ id, timestamp, breach, warning string }{
		{"2026-12-14T00:00:00Z", good, "", "its id was minted later than now"},
		{"2027-01-31T00:00:00Z", good, "", "its id was minted later than now"},
		{"2027-02-01T00:00:00Z", good, "would seal", ""},
		{good, "2026-12-14T12:00:00Z", "", "its timestamp is later than now"},
		{good, "2026-12-14T12:00:01Z", "more than 24 hours", ""},
	} {
		f := workspace(t)
		p := f.act(c.id, 1, f.put("a", 1, empty), "trial", byHarness, "")
		f[p] = strings.Replace(f[p], "timestamp: "+c.id, "timestamp: "+c.timestamp, 1)
		r := check(t, f.write(t))
		if c.breach != "" {
			only(t, r, Breach, p, c.breach)
			wantStanding(t, r.Versions[0], "")
			continue
		}
		only(t, r, Breach)
		has(t, r, Warning, p, c.warning)
		wantStanding(t, r.Versions[0], "trial")
	}
}

// indexed gives a workspace with two acts in a sealed month and one in an open
// one, with a right index.
func indexed(t *testing.T) (f tree, sealed []string, open string) {
	f = workspace(t)
	ref := f.put("a", 1, empty)
	sealed = []string{
		f.act("2026-10-05T10:00:00Z", 1, ref, "drafted", byHarness, ""),
		f.act("2026-10-06T10:00:00Z", 2, ref, "trial", byHarness, ""),
	}
	open = f.act("2026-12-05T10:00:00Z", 3, ref, "standing", byPerson, "")
	f["index.yaml"] = "format: technes/0.1\nsegments:\n  - path: index/2026-10.yaml\n    count: 2\nentries:\n" + f.entryOf(open)
	f["index/2026-10.yaml"] = "format: technes/0.1\nentries:\n" + f.entryOf(sealed[0]) + f.entryOf(sealed[1])
	return f, sealed, open
}

func TestIndex(t *testing.T) {
	const root, seg = "index.yaml", "index/2026-10.yaml"
	id := func(p string) string { return strings.TrimSuffix(filepath.Base(p), ".yaml") }
	for _, c := range []struct {
		name  string
		do    func(f tree, sealed []string, open string) []string // gives the parts of the finding
		level string
	}{
		{"right", func(tree, []string, string) []string { return nil }, Breach},
		{"late merge", func(f tree, s []string, _ string) []string {
			late := f.act("2026-10-07T10:00:00Z", 9, f.ref("a/v1/a"), "trial", byHarness, "")
			return []string{root, "holds 3 files, and its count is 2", late}
		}, Breach},
		{"act removed", func(f tree, s []string, _ string) []string {
			delete(f, s[0])
			return []string{root, "holds 1 files", "no file: " + id(s[0])}
		}, Breach},
		{"one for another", func(f tree, s []string, _ string) []string {
			delete(f, s[0])
			late := f.act("2026-10-07T10:00:00Z", 9, f.ref("a/v1/a"), "trial", byHarness, "")
			return []string{seg, late, id(s[0])}
		}, Breach},
		{"late merge, no segment file", func(f tree, s []string, _ string) []string {
			delete(f, seg)
			f[root] = strings.Replace(f[root], "count: 2", "count: 1", 1)
			return []string{root, "holds 2 files", s[0], s[1]}
		}, Breach},
		{"sealed act edited", func(f tree, s []string, _ string) []string {
			f[s[0]] = strings.Replace(f[s[0]], "drafted", "trial", 1)
			return []string{seg, id(s[0]), "neither may change"}
		}, Breach},
		{"no index", func(f tree, s []string, _ string) []string {
			delete(f, root)
			return []string{root, "there is no index"}
		}, Warning},
		{"no segment file", func(f tree, s []string, _ string) []string {
			delete(f, seg)
			return []string{root, seg + ", which is not there"}
		}, Warning},
		{"segment not listed", func(f tree, s []string, _ string) []string {
			f[root] = strings.Split(f[root], "segments:")[0] + "segments: []\nentries:" + strings.Split(f[root], "entries:")[1]
			return []string{root, "does not list " + seg}
		}, Warning},
		{"sealed and no segment", func(f tree, s []string, _ string) []string {
			delete(f, seg)
			f[root] = strings.Split(f[root], "segments:")[0] + "segments: []\nentries:" + strings.Split(f[root], "entries:")[1]
			return []string{root, "2026-10 is sealed", "no segment"}
		}, Warning},
		{"entry missing", func(f tree, s []string, open string) []string {
			f[root] = strings.Split(f[root], "entries:")[0] + "entries: []\n"
			return []string{root, "no entry for " + id(open)}
		}, Warning},
		{"entry for nothing", func(f tree, s []string, open string) []string {
			f[root] = f[root] + strings.Replace(f.entryOf(open), "0003\n", "0004\n", 1)
			return []string{root, "has an entry for", "0004"}
		}, Warning},
		{"entry differs", func(f tree, s []string, open string) []string {
			f[root] = strings.Replace(f[root], "standing: standing", "standing: trial", 1)
			return []string{root, id(open), "not what the act says"}
		}, Warning},
		{"hidden files", func(f tree, s []string, open string) []string {
			f["acts/2026-10/.DS_Store"], f["index/.DS_Store"] = "x", "x"
			return nil
		}, Warning},
		{"no entries", func(f tree, s []string, open string) []string {
			f[root] = strings.Split(f[root], "entries:")[0]
			return []string{root, "entries is missing"}
		}, Breach},
		{"no entries in a segment", func(f tree, s []string, open string) []string {
			f[seg] = "format: technes/0.1\n"
			return []string{seg, "entries is missing"}
		}, Breach},
		{"stray file", func(f tree, s []string, open string) []string {
			f["index/notes.txt"] = "hello"
			return []string{"index/notes.txt"}
		}, Warning},
		{"wrong format", func(f tree, s []string, open string) []string {
			f[root] = strings.Replace(f[root], "0.1", "0.2", 1)
			return []string{root, "format must be"}
		}, Breach},
		{"not YAML", func(f tree, s []string, open string) []string {
			f[root] = "a: ["
			return []string{root, "not YAML"}
		}, Breach},
		{"extra key", func(f tree, s []string, open string) []string {
			f[seg] = strings.Replace(f[seg], "entries:\n", "entries:\n  - {id: act_0, skill: a, standing: b, timestamp: c, author: d}\n", 1)
			return []string{seg, "exactly id, skill, standing and timestamp"}
		}, Breach},
		{"unsorted", func(f tree, s []string, open string) []string {
			f[seg] = "format: technes/0.1\nentries:\n" + f.entryOf(s[1]) + f.entryOf(s[0])
			return []string{seg, "sorted by id"}
		}, Breach},
		{"path outside", func(f tree, s []string, open string) []string {
			f[root] = strings.Replace(f[root], "segments:\n", "segments:\n  - path: ../x.yaml\n    count: 1\n", 1)
			return []string{root, "a segment must have a path"}
		}, Breach},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, sealed, open := indexed(t)
			parts := c.do(f, sealed, open)
			r := check(t, f.write(t))
			only(t, r, c.level, parts...)
			if c.level == Warning || c.name == "right" {
				only(t, r, Breach)
			}
		})
	}
}

// An id from a broken clock seals nothing, so October's entries may stay open.
func TestBrokenClockSealsNothing(t *testing.T) {
	f := workspace(t)
	ref := f.put("a", 1, empty)
	open := f.act("2026-12-05T10:00:00Z", 1, ref, "trial", byHarness, "")
	f.act("2027-03-05T10:00:00Z", 2, ref, "trial", byHarness, "")
	f["index.yaml"] = "format: technes/0.1\nentries:\n" + f.entryOf(open)
	for _, w := range list(check(t, f.write(t)), Warning) {
		if strings.Contains(w, "is sealed") {
			t.Error(w)
		}
	}
}

func TestChangesNothing(t *testing.T) {
	f, _, _ := indexed(t)
	root := f.write(t)
	check(t, root)
	count := 0
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		count++
		rel, _ := filepath.Rel(root, p)
		data, err := os.ReadFile(p)
		if string(data) != f[filepath.ToSlash(rel)] {
			t.Errorf("%s changed", rel)
		}
		return err
	})
	if err != nil || count != len(f) {
		t.Errorf("%d files, want %d: %v", count, len(f), err)
	}
}
