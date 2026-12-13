package validate

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The scenarios in ../openspec/specs, which whoever built the validator had not
// seen. Each is tested here under its own title, or is in outOfReach.

// outOfReach gives the scenarios a validator can't decide, and why.
var outOfReach = map[string]string{
	"A conversation has a URL and an episode":           "which record is better is the writer's judgement",
	"A conversation has a share link":                   "references are opaque",
	"Only a link that grants access exists":             "references are opaque",
	"A step comes from a manual":                        "references are opaque",
	"The relationship is described":                     "about the README's text",
	"A reader looks for normative coupling":             "about the README's text",
	"A claim is retracted":                              "staleness needs the claims",
	"A standing skill goes stale":                       "staleness needs the claims",
	"An episode's source is gone":                       "staleness needs the episodes",
	"A superseded version's claim is retracted":         "staleness needs the claims",
	"A workspace moves to a later version":              "there is no later version yet",
	"A listed act is gone":                              "about what a rebuild does",
	"An act is corrected on its branch":                 "the files don't show what is shared",
	"A draft is revised on its branch":                  "the files don't show what is shared",
	"A version is renumbered before a merge":            "the files don't show that a version was renumbered",
	"Two versions are standing":                         "about which version a reader offers",
	"A harness meets a version it did not write":        "about what a harness does",
	"A standing skill fails in use":                     "about what a harness does",
	"A host without technes reads a skill":              "about a host; the skill being a valid Agent Skill is tested",
	"A conforming skill is validated as an Agent Skill": "tested against skills-ref in TestReadmeSkillAgrees",
}

func adapted(refs ...string) string {
	if len(refs) == 1 {
		return "adapted_from: " + refs[0] + "\n"
	}
	return "adapted_from:\n  - " + strings.Join(refs, "\n  - ") + "\n"
}

func over(refs ...string) string {
	if len(refs) == 1 {
		return "supersedes: " + refs[0] + "\n"
	}
	return "supersedes:\n  - " + strings.Join(refs, "\n  - ") + "\n"
}

// walk follows supersedes through a report, as a reader giving a lineage does.
func walk(t *testing.T, r *Report, from string) (reached, origins []string) {
	t.Helper()
	todo := []string{from}
	for len(todo) > 0 {
		s := todo[0]
		todo = todo[1:]
		if slices.Contains(reached, s) {
			continue
		}
		reached = append(reached, s)
		v := version(t, r, s)
		origins = append(origins, v.AdaptedFrom...)
		for _, ref := range v.Supersedes {
			to, d, _ := strings.Cut(ref, "@")
			if *version(t, r, to).Digest == d {
				todo = append(todo, to)
			}
		}
	}
	return reached, origins
}

// sole is a workspace with one version and the acts given about it.
type step struct{ day, standing, source, policy string }

func sole(t *testing.T, steps ...step) (tree, []string) {
	t.Helper()
	f := workspace(t)
	ref := f.put("a", 1, empty)
	var files []string
	for i, s := range steps {
		files = append(files, f.act("2026-12-"+s.day+"T10:00:00Z", i+1, ref, s.standing, s.source, s.policy))
	}
	return f, files
}

// history checks the standing after some acts. The act at bad, if any, must be
// reported as invalid, and nothing else may be. The workspace is valid.
func history(want string, bad int, steps ...step) func(*testing.T) {
	return func(t *testing.T) {
		f, files := sole(t, steps...)
		r := check(t, f.write(t))
		only(t, r, Breach)
		if bad < 0 {
			onlyInvalid(t, r)
		} else {
			onlyInvalid(t, r, files[bad])
		}
		wantStanding(t, r.Versions[0], want)
	}
}

const published = "https://github.com/anthropics/skills/tree/main/skills/pdf"

// added puts a file in a standing version, which then is not what was approved.
func added(name string) func(*testing.T) {
	return func(t *testing.T) {
		f, files := sole(t, step{"01", "standing", byPerson, ""})
		f["skills/a/v1/a/"+name] = "x"
		r := check(t, f.write(t))
		only(t, r, Breach, files[0], "the digest given for")
		wantStanding(t, r.Versions[0], "")
		delete(f, "skills/a/v1/a/"+name)
		wantStanding(t, valid(t, f).Versions[0], "standing")
	}
}

// slip is a trial and then a standing act whose source went wrong: the second
// must be a breach, and give the version no standing.
func slip(source, beside, breach string) func(*testing.T) {
	return func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byHarness, ""}, step{"02", "standing", source, ""})
		f[files[1]] += beside
		r := check(t, f.write(t))
		only(t, r, Breach, files[1], breach)
		wantStanding(t, r.Versions[0], "trial")
	}
}

// alone checks one skill outside a workspace.
func alone(t *testing.T, reasons string) *Report {
	t.Helper()
	return check(t, tree{"SKILL.md": skillMD("a"), "technes.yaml": reasons}.writeAs(t, "a"))
}

// valid checks a workspace that must have no breach.
func valid(t *testing.T, f tree) *Report {
	t.Helper()
	r := check(t, f.write(t))
	only(t, r, Breach)
	return r
}

var scenarios = map[string]func(*testing.T){
	// profile-declaration
	"A declared skill is read": func(t *testing.T) {
		r := alone(t, empty)
		only(t, r, Breach)
		if got := r.Versions[0].Profile; got != "technes/0.1" {
			t.Errorf("profile %q", got)
		}
	},
	"A skill without the key is read": func(t *testing.T) {
		r := check(t, tree{"SKILL.md": "---\nname: a\ndescription: A.\n---\n", "technes.yaml": "rests_on: 7\n"}.writeAs(t, "a"))
		only(t, r, Breach)
	},

	"A skill has a host's own field": func(t *testing.T) {
		r := check(t, tree{"SKILL.md": strings.Replace(skillMD("a"), "metadata:", "model: opus\nmetadata:", 1), "technes.yaml": empty}.writeAs(t, "a"))
		only(t, r, Breach)
		only(t, r, Warning, "does not define: model")
	},
	"The reference validator is more lenient": func(t *testing.T) {
		r := check(t, tree{"SKILL.md": strings.Replace(skillMD("a"), "metadata:", "metadata:\n  version: 1.0", 1), "technes.yaml": empty}.writeAs(t, "a"))
		only(t, r, Breach, "metadata.version must be a string")
	},
	"An undeclared skill is in a workspace": func(t *testing.T) {
		f, files := undeclared(t)
		r := check(t, f.write(t))
		if len(list(r, Breach)) != 2 || len(r.Versions) != 0 {
			t.Errorf("breaches %v, versions %v", list(r, Breach), r.Versions)
		}
		has(t, r, Breach, "a/v1/a/SKILL.md [Declaration]", "must declare")
		has(t, r, Breach, files[0], "a/v1/a is not in the workspace")
	},
	"The same skill is checked on its own": func(t *testing.T) {
		f, _ := undeclared(t)
		only(t, check(t, filepath.Join(f.write(t), "skills", "a", "v1", "a")), Breach)
	},
	"A later skill is in an earlier workspace": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 1, empty)
		f["skills/a/v1/a/SKILL.md"] = strings.Replace(skillMD("a"), "0.1", "0.2", 1)
		only(t, check(t, f.write(t)), Breach, "a/v1/a/SKILL.md [Declaration]", "technes/0.2", "later")
	},

	// validation
	"A plain statement of form is broken": func(t *testing.T) {
		f := workspace(t)
		f["technes.yaml"] = strings.Replace(f["technes.yaml"], "person: "+person+"\n", "", 1)
		only(t, check(t, f.write(t)), Breach, "person is missing")
	},
	"A recommendation is not followed": func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byHarness, ""})
		f[files[0]] = "type: act\n" + strings.Replace(f[files[0]], "type: act\n", "", 1)
		has(t, valid(t, f), Warning, files[0], "order")
	},
	"An origin is repeated": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 2, empty+over(f.put("a", 1, empty+adapted(published)))+adapted(published))
		valid(t, f)
	},
	"A workspace follows a later version": func(t *testing.T) {
		f := workspace(t)
		f["technes.yaml"] = strings.Replace(f["technes.yaml"], "0.1", "0.2", 1)
		noVerdict(t, f.write(t), "technes/0.2")
	},
	"A skill follows a later version": func(t *testing.T) {
		noVerdict(t, tree{"SKILL.md": strings.Replace(skillMD("a"), "0.1", "0.2", 1)}.writeAs(t, "a"), "technes/0.2")
	},
	"A file has an unknown key": func(t *testing.T) { only(t, alone(t, empty+"colour: blue\n"), Breach) },
	"A skill has a workspace key": func(t *testing.T) {
		r := alone(t, empty+"workspace: {}\n")
		only(t, r, Breach, "must not have a workspace key")
		if r.Kind != "skill" {
			t.Error(r.Kind)
		}
	},
	"A workspace has no workspace key": func(t *testing.T) {
		r := check(t, tree{"technes.yaml": "format: technes/0.1\nperson: me\n"}.write(t))
		only(t, r, Breach, "workspace is missing")
		if r.Kind != "workspace" {
			t.Error(r.Kind)
		}
	},
	"A skill in a workspace is checked by its own path": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 2, empty+over(f.put("a", 1, empty)))
		at := "skills/a/v2/a/"
		inside := check(t, filepath.Join(f.write(t), filepath.FromSlash(at)))
		outside := check(t, tree{"SKILL.md": f[at+"SKILL.md"], "technes.yaml": f[at+"technes.yaml"]}.writeAs(t, "a"))
		only(t, inside, Breach)
		has(t, inside, Warning, "a/v1/a", "unresolved")
		if !slices.Equal(inside.Findings, outside.Findings) {
			t.Errorf("inside %v, outside %v", inside.Findings, outside.Findings)
		}
	},

	// file-format
	"An identifier looks like a number": func(t *testing.T) {
		only(t, alone(t, "rests_on: []\ndrawn_from:\n  - 4821\n"), Breach, "must be a string, not integer")
		only(t, alone(t, "rests_on: []\ndrawn_from:\n  - \"4821\"\n"), Breach)
	},
	"A plain value looks like a date": func(t *testing.T) {
		only(t, alone(t, "rests_on: []\ndrawn_from:\n  - 2026-12-08\n"), Breach)
		history("trial", -1, step{"01", "trial", byHarness, ""})(t) // its timestamp has no quotes
	},
	"A key is written twice": faulty("source:", "source:\n  harness: other", "twice"),
	"A file holds two documents": func(t *testing.T) {
		only(t, alone(t, empty+"---\n"+empty), Breach, "more than one")
	},
	"A list is left blank": func(t *testing.T) {
		only(t, alone(t, "rests_on: []\ndrawn_from:\n"), Breach, "drawn_from must be a list, not null")
	},
	"A timestamp is in lowercase":  faulty("2026-12-01T10:00:00Z", "2026-12-01t10:00:00z", "of the form"),
	"A timestamp is a leap second": faulty("2026-12-01T10:00:00Z", "2026-11-30T23:59:60Z", "of the form"),
	"A workspace id has a prefix": func(t *testing.T) {
		f := workspace(t)
		f["technes.yaml"] = strings.Replace(f["technes.yaml"], "id: ", "id: ws_", 1)
		only(t, check(t, f.write(t)), Breach, "workspace.id")
	},
	"A version has a leading zero": func(t *testing.T) {
		r := check(t, tree{"SKILL.md": strings.Replace(skillMD("a"), "0.1", "0.01", 1), "technes.yaml": empty}.writeAs(t, "a"))
		only(t, r, Breach, "metadata.technes")
	},
	"An entry is blank": func(t *testing.T) {
		only(t, alone(t, "rests_on: [\"  \"]\ndrawn_from: []\n"), Breach, "entry 1 of rests_on")
	},
	"An entry is repeated": func(t *testing.T) {
		r := alone(t, "rests_on: [c, c]\ndrawn_from: []\n")
		only(t, r, Breach)
		only(t, r, Warning, "more than once")
	},
	"A skill claims a standing": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 1, empty+"standing: standing\n")
		r := check(t, f.write(t))
		only(t, r, Breach, "a/v1/a/technes.yaml", "standing key")
		wantStanding(t, r.Versions[0], "")
	},

	// what a version may hold
	"A desktop adds a file": func(t *testing.T) {
		f, _ := sole(t, step{"01", "standing", byPerson, ""})
		f["skills/a/v1/a/.DS_Store"] = "x"
		r := valid(t, f)
		has(t, r, Warning, "skills/a/v1/a/.DS_Store", "not part of the version")
		wantStanding(t, r.Versions[0], "standing")
	},
	"A script leaves compiled code": added("scripts/__pycache__/run.cpython-313.pyc"),
	"A hidden file is added":        added(".config"),
	"A version holds a link": func(t *testing.T) {
		f, files := sole(t, step{"01", "standing", byPerson, ""})
		root := f.write(t)
		if err := os.Symlink("SKILL.md", filepath.Join(root, "skills/a/v1/a/link")); err != nil {
			t.Skip(err)
		}
		r := check(t, root)
		has(t, r, Breach, "skills/a/v1/a", "symbolic link")
		has(t, r, Breach, files[0], "can't be given a digest")
		wantStanding(t, r.Versions[0], "")
	},
	"One name is written in two ways": func(t *testing.T) {
		digests := map[string]bool{}
		for _, name := range []string{"caf\u00e9.md", "cafe\u0301.md"} {
			r := check(t, tree{"SKILL.md": skillMD("a"), "technes.yaml": empty, name: "x"}.writeAs(t, "a"))
			only(t, r, Breach)
			digests[*r.Versions[0].Digest] = true
		}
		if len(digests) != 2 {
			t.Error("the digests are the same")
		}
	},
	"A skill is not in a version": func(t *testing.T) {
		f := workspace(t)
		f["skills/search-web/SKILL.md"] = skillMD("search-web")
		only(t, check(t, f.write(t)), Breach, "skills/search-web/SKILL.md")
	},
	"A note lies beside the skills": func(t *testing.T) {
		f := workspace(t)
		f["skills/README.md"], f["skills/.gitkeep"], f["skills/.cache/x/y"] = "x", "", "x"
		only(t, valid(t, f), Warning, "skills/README.md")
		f["skills/.cache/x/SKILL.md"] = skillMD("x")
		only(t, check(t, f.write(t)), Breach, "skills/.cache/x/SKILL.md")
	},
	"A version holds an example skill": func(t *testing.T) {
		f := workspace(t)
		f["skills/a/v1/a/examples/hello/SKILL.md"] = "---\nname: hello\ndescription: A.\n---\n"
		f.put("a", 1, empty)
		if r := valid(t, f); len(r.Versions) != 1 {
			t.Errorf("%d versions", len(r.Versions))
		}
	},
	"Two versions name each other": func(t *testing.T) {
		f := workspace(t)
		a := f.put("a", 1, over(f.put("b", 1, empty))+empty)
		f.put("b", 1, over(a)+empty) // changed after a named it
		r := check(t, f.write(t))
		only(t, r, Breach, "skills/a/v1/a/technes.yaml", "the digest given for b/v1/b")
		for from, want := range map[string][]string{"a/v1/a": {"a/v1/a"}, "b/v1/b": {"b/v1/b", "a/v1/a"}} {
			if got, _ := walk(t, r, from); !slices.Equal(got, want) {
				t.Errorf("from %s: %v", from, got)
			}
		}
	},
	"An origin looks like a version that isn't here": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 1, empty+adapted("gone/v3/gone@sha256:"+strings.Repeat("0", 64)))
		r := valid(t, f)
		for _, w := range list(r, Warning) {
			if strings.Contains(w, "gone") {
				t.Error(w)
			}
		}
	},
	"A version is both replaced and adapted": func(t *testing.T) {
		f := workspace(t)
		b := f.put("b", 1, empty)
		f.put("a", 1, empty+over(b)+adapted(b))
		has(t, valid(t, f), Warning, "skills/a/v1/a/technes.yaml", "supersedes and in adapted_from")
	},
	"A URL has a password in it": func(t *testing.T) {
		const secret = "https://ben:hunter2@example.com/log"
		r := alone(t, "rests_on: []\ndrawn_from:\n  - epi_1\n  - "+secret+"\n  - "+secret+"\n")
		only(t, r, Breach)
		has(t, r, Warning, "entry 2 of drawn_from", "grants access")
		for _, w := range list(r, Warning) {
			if strings.Contains(w, "hunter2") {
				t.Error("a warning repeats the password")
			}
		}
	},

	// act-index
	"An act has just been written": func(t *testing.T) {
		f, _, _ := indexed(t)
		late := f.act("2026-12-06T10:00:00Z", 7, f.ref("a/v1/a"), "retired", byPerson, "")
		has(t, valid(t, f), Warning, "index.yaml", "no entry for "+strings.TrimSuffix(filepath.Base(late), ".yaml"))
	},
	"There is no index": func(t *testing.T) {
		f, _ := sole(t, step{"01", "trial", byHarness, ""})
		has(t, valid(t, f), Warning, "there is no index")
	},
	"A late act is the first of its month": func(t *testing.T) {
		f, _ := sole(t, step{"01", "trial", byHarness, ""})
		f["index.yaml"] = "format: technes/0.1\nsegments: []\nentries: []\n"
		f.act("2026-10-06T10:00:00Z", 7, f.ref("a/v1/a"), "drafted", byHarness, "")
		has(t, valid(t, f), Warning, "index.yaml", "2026-10 is sealed")
	},
	"A late merge adds an act": func(t *testing.T) {
		f, late := lateMerge(t)
		only(t, check(t, f.write(t)), Breach, "index.yaml", late)
	},
	"A sealed act is removed": func(t *testing.T) {
		f, sealed, _ := indexed(t)
		delete(f, sealed[0])
		only(t, check(t, f.write(t)), Breach, "index.yaml", strings.TrimSuffix(filepath.Base(sealed[0]), ".yaml"))
	},
	"A late act is already shared": func(t *testing.T) { // what the rebuild leaves
		f, late := lateMerge(t)
		f["index/2026-10.yaml"] += f.entryOf(late)
		f["index.yaml"] = strings.Replace(f["index.yaml"], "count: 2", "count: 3", 1)
		only(t, valid(t, f), Warning)
	},
	"A malformed file has a later id": func(t *testing.T) {
		const at = "2027-01-05T10:00:00Z" // two months after November, and one after now
		f, _ := sole(t)
		nov := f.act("2026-11-05T10:00:00Z", 1, f.ref("a/v1/a"), "trial", byHarness, "")
		f["index.yaml"] = "format: technes/0.1\nsegments: []\nentries:\n" + f.entryOf(nov)
		bad := f.act(at, 2, f.ref("a/v1/a"), "trial", byHarness, "")
		f[bad] = strings.Replace(strings.Replace(f[bad], "standing: trial\n", "", 1), "timestamp: "+at, "timestamp: 2026-12-05T10:00:00Z", 1)
		r := check(t, f.write(t))
		only(t, r, Breach, bad, "standing is missing")
		for _, w := range list(r, Warning) {
			if strings.Contains(w, "index.yaml") {
				t.Error(w)
			}
		}
	},
	"An open month has a segment": func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byHarness, ""})
		f["index.yaml"] = "format: technes/0.1\nsegments:\n  - path: index/2026-12.yaml\n    count: 1\nentries:\n" + f.entryOf(files[0])
		f["index/2026-12.yaml"] = "format: technes/0.1\nentries:\n" + f.entryOf(files[0])
		only(t, check(t, f.write(t)), Breach, "index/2026-12.yaml", "not sealed")
	},
	"No month is sealed": func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byHarness, ""})
		f["index.yaml"] = "format: technes/0.1\nentries:\n" + f.entryOf(files[0])
		only(t, check(t, f.write(t)), Breach, "index.yaml", "segments is missing")
		f["index.yaml"] = "format: technes/0.1\nsegments: []\nentries:\n" + f.entryOf(files[0])
		only(t, valid(t, f), Warning)
	},
	"An empty acts directory is kept in git": func(t *testing.T) {
		f := workspace(t)
		f["acts/.gitkeep"] = ""
		only(t, valid(t, f), Warning)
	},
	"A sealed month has a file the system added": func(t *testing.T) {
		f, _, _ := indexed(t)
		f["acts/2026-10/.DS_Store"] = "x"
		only(t, valid(t, f), Warning)
	},
	"An act has the wrong file extension": func(t *testing.T) {
		f, files := sole(t, step{"01", "standing", byPerson, ""}, step{"02", "retired", byPerson, ""})
		wrong := strings.TrimSuffix(files[1], "yaml") + "yml"
		f[wrong] = f[files[1]]
		delete(f, files[1])
		r := check(t, f.write(t))
		only(t, r, Breach, wrong)
		wantStanding(t, r.Versions[0], "standing")
	},

	// skill-reasons
	"A skill's reasons are read": func(t *testing.T) {
		only(t, alone(t, "rests_on: [a-claim]\ndrawn_from: [an-episode]\n"), Breach)
		has(t, alone(t, "rests_on: []\n"), Breach, "drawn_from")
		has(t, alone(t, "drawn_from: []\n"), Breach, "rests_on")
	},
	"A declared skill has no technes.yaml": func(t *testing.T) {
		r := check(t, tree{"SKILL.md": skillMD("a")}.writeAs(t, "a"))
		only(t, r, Breach, "technes.yaml")
	},
	"A writer records a reason": func(t *testing.T) {
		has(t, alone(t, "rests_on:\n  - ref: c\n    statement: It is so.\ndrawn_from: []\n"), Breach, "rests_on")
	},
	"A skill is learned in a conversation with no episode": opaque("https://claude.ai/chat/0123"),
	"A skill is learned from a failed run":                 opaque("https://github.com/o/r/actions/runs/4821"),
	"A validator meets a URL":                              opaque("https://claude.ai/chat/0123"),
	"A validator checks references it cannot resolve":      opaque("urn:nothing:resolves:this"),

	// skill-versions
	"A harness improves a skill": func(t *testing.T) { changed(t, "SKILL.md", skillMD("a")+"And this.\n") },
	"A new reason is found": func(t *testing.T) {
		changed(t, "technes.yaml", "rests_on: [a-claim]\ndrawn_from: []\n")
	},
	"A version's lineage is walked": func(t *testing.T) {
		f := workspace(t)
		b1 := f.put("b", 1, empty)
		a1 := f.put("a", 1, empty)
		a2 := f.put("a", 2, empty+over(a1, b1))
		f.put("a", 3, empty+over(a2))
		got, _ := walk(t, valid(t, f), "a/v3/a")
		if want := []string{"a/v3/a", "a/v2/a", "a/v1/a", "b/v1/b"}; !slices.Equal(got, want) {
			t.Errorf("reached %v, want %v", got, want)
		}
	},
	"A version is reached by two routes": func(t *testing.T) {
		f := workspace(t)
		a1 := f.put("a", 1, empty)
		b1, c1 := f.put("b", 1, empty+over(a1)), f.put("c", 1, empty+over(a1))
		f.put("d", 1, empty+over(b1, c1))
		got, _ := walk(t, valid(t, f), "d/v1/d")
		if want := []string{"d/v1/d", "b/v1/b", "c/v1/c", "a/v1/a"}; !slices.Equal(got, want) {
			t.Errorf("reached %v, want %v", got, want)
		}
	},
	"A skill is renamed": func(t *testing.T) {
		f := workspace(t)
		s1 := f.put("search-web", 1, empty)
		s2 := f.put("search-web", 2, empty+over(s1))
		s3 := f.put("search-web", 3, empty+over(s2))
		f.put("web-search", 1, empty+over(s3))
		valid(t, f)
	},
	"Two skills are merged into a new one": func(t *testing.T) {
		f := workspace(t)
		n, w := f.put("search-news", 1, empty), f.put("search-web", 1, empty)
		f.put("search", 1, empty+over(n, w))
		valid(t, f)

		n2 := f.put("search-news", 2, empty+over(n))
		f.put("search", 1, empty+over(n, n2))
		has(t, check(t, f.write(t)), Breach, "search/v1", "more than one version of search-news")
	},
	"One skill is merged into another": func(t *testing.T) {
		f := workspace(t)
		w1 := f.put("search-web", 1, empty)
		w2 := f.put("search-web", 2, empty+over(w1))
		w3 := f.put("search-web", 3, empty+over(w2))
		n1 := f.put("search-news", 1, empty)
		n2 := f.put("search-news", 2, empty+over(n1))
		f.put("search-web", 4, empty+over(w3, n2))
		valid(t, f)
	},
	"A skill is split": func(t *testing.T) {
		f := workspace(t)
		s1 := f.put("search", 1, empty)
		s2 := f.put("search", 2, empty+over(s1))
		f.put("search-web", 1, empty+over(s2))
		f.put("search-news", 1, empty+over(s2))
		valid(t, f)
	},
	"A first version names its own skill": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 1, empty+over("a/v2/a"+zeros))
		has(t, check(t, f.write(t)), Breach, "a/v1/a", "versions of other skills only")
	},
	"One version is superseded": func(t *testing.T) {
		f := workspace(t)
		f.put("b", 1, empty+over(f.put("a", 1, empty)))
		valid(t, f)
	},
	"A list of one": func(t *testing.T) {
		f := workspace(t)
		f.put("b", 1, empty+"supersedes:\n  - "+f.put("a", 1, empty)+"\n")
		only(t, check(t, f.write(t)), Breach, "b/v1/b", "two or more")
	},
	"A standing skill is renamed": func(t *testing.T) {
		f := workspace(t)
		a1 := f.put("a", 1, empty)
		f.act("2026-12-05T10:00:00Z", 1, a1, "standing", byPerson, "")
		f.put("b", 1, empty+over(a1))
		r := valid(t, f)
		wantStanding(t, version(t, r, "a/v1/a"), "standing")
		wantStanding(t, version(t, r, "b/v1/b"), "")
	},
	"A superseded version is missing from its workspace": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 2, empty+over("a/v1/a"+zeros))
		only(t, check(t, f.write(t)), Breach, "a/v2/a", "a/v1/a is not in the workspace")
	},
	"A copied skill is checked on its own": func(t *testing.T) {
		r := alone(t, empty+over("a/v1/a"+zeros))
		only(t, r, Breach)
		has(t, r, Warning, "a/v1/a", "unresolved")
	},
	"Two versions share a name": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 2, empty+over(f.put("a", 1, empty)))
		r := valid(t, f)
		a, b := r.Versions[0], r.Versions[1]
		if a.Skill == b.Skill || *a.Digest == *b.Digest {
			t.Errorf("not told apart: %v %v", a, b)
		}
	},

	// skill-origins
	"A skill is copied from a repository": from(adapted(published + zeros)),
	"A skill is made from two others":     from(adapted(published, "https://example.com/b")),
	"A skill is based on another in the same workspace": func(t *testing.T) {
		f := workspace(t)
		f.put("b", 1, empty+adapted(f.put("a", 1, empty)))
		r := valid(t, f)
		if v := version(t, r, "b/v1/b"); len(v.AdaptedFrom) != 1 || len(v.Supersedes) != 0 {
			t.Errorf("adapted from %v, supersedes %v", v.AdaptedFrom, v.Supersedes)
		}
	},
	"A validator meets an origin it cannot reach": from(adapted("https://example.invalid/gone")),
	"An ordinary Agent Skill is brought in": func(t *testing.T) {
		from(adapted(published))(t)
		f := workspace(t)
		f.put("a", 1, empty)
		f["skills/a/v1/a/SKILL.md"] = "---\nname: a\ndescription: A.\n---\n"
		has(t, check(t, f.write(t)), Breach, "a/v1/a", "declare")
	},
	"A technes skill with a history is brought in": from(adapted("https://example.com/a/v3/a" + zeros)),
	"The name is already taken": func(t *testing.T) {
		f := workspace(t)
		a2 := f.put("a", 2, empty+over(f.put("a", 1, empty)))
		f.put("a", 3, empty+over(a2)+adapted(published))
		valid(t, f)
	},
	"The original was standing practice elsewhere": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 1, empty+adapted(published))
		wantStanding(t, valid(t, f).Versions[0], "")
	},
	"The original is updated": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 2, empty+over(f.put("a", 1, empty+adapted(published+"/v1")))+adapted(published+"/v2"))
		valid(t, f)
	},
	"A later version's origin is asked for": func(t *testing.T) {
		f := workspace(t)
		f.put("a", 2, empty+over(f.put("a", 1, empty+adapted(published))))
		if _, got := walk(t, valid(t, f), "a/v2/a"); !slices.Equal(got, []string{published}) {
			t.Errorf("origins %v", got)
		}
	},

	// skill-standing
	"A skill is listed": func(t *testing.T) {
		f := workspace(t)
		ref := f.put("a", 1, empty)
		before := *valid(t, f).Versions[0].Digest
		f.act("2026-12-05T10:00:00Z", 1, ref, "standing", byPerson, "")
		v := valid(t, f).Versions[0]
		wantStanding(t, v, "standing")
		if *v.Digest != before {
			t.Error("the digest changed")
		}
	},
	"A version's history is read": history("retired", -1,
		step{"01", "drafted", byHarness, ""}, step{"02", "trial", byHarness, ""}, step{"03", "standing", byPerson, ""}, step{"04", "retired", byPerson, ""}),
	"The latest act is invalid": history("trial", 1,
		step{"01", "trial", byHarness, ""}, step{"02", "standing", byHarness, ""}),
	"Two branches are merged": history("standing", 2,
		step{"01", "trial", byHarness, ""}, step{"02", "standing", byPerson, ""}, step{"03", "retired", byHarness, ""}),
	"A harness tries to list its own draft": func(t *testing.T) {
		history("drafted", 1, step{"01", "drafted", byHarness, ""}, step{"02", "standing", "\n  harness: claude", ""})(t)
	},
	"A person's policy lists a skill": history("standing", -1,
		step{"01", "trial", byHarness, ""}, step{"02", "standing", byHarness, "after-a-week"}),
	"A harness writes a new skill": history("trial", -1,
		step{"01", "drafted", byHarness, ""}, step{"02", "trial", byHarness, ""}),
	"A trial fails": history("retired", -1,
		step{"01", "trial", byHarness, ""}, step{"02", "retired", byHarness, ""}),
	"A harness retires a standing skill": history("standing", 1,
		step{"01", "standing", byPerson, ""}, step{"02", "retired", byHarness, ""}),
	"A harness demotes a standing skill": func(t *testing.T) {
		for _, s := range []string{"trial", "drafted"} {
			history("standing", 1, step{"01", "standing", byHarness, "p"}, step{"02", s, byHarness, ""})(t)
		}
	},
	"A harness revives a skill the person retired": history("retired", 1,
		step{"01", "retired", byPerson, ""}, step{"02", "trial", byHarness, ""}),
	"The person retires a standing skill": history("retired", -1,
		step{"01", "standing", byPerson, ""}, step{"02", "retired", byPerson, ""}),
	"A policy retires a stale skill": history("retired", -1,
		step{"01", "standing", byPerson, ""}, step{"02", "retired", byHarness, "retire-stale"}),
	"Two people use the same skill": func(t *testing.T) {
		mine, _ := sole(t, step{"01", "standing", byPerson, ""})
		theirs, _ := sole(t)
		theirs["technes.yaml"] = strings.Replace(theirs["technes.yaml"], person, "https://example.com/colleague", 1)
		wantStanding(t, valid(t, mine).Versions[0], "standing")
		wantStanding(t, valid(t, theirs).Versions[0], "")
	},
	"A team adopts a skill": history("standing", -1,
		step{"01", "standing", byOther, "what-the-team-adopts"}),
	"A team adopts a skill and a member has no such policy": history("", 0,
		step{"01", "standing", byOther, ""}),
	"A colleague retires a standing skill": history("standing", 1,
		step{"01", "standing", byPerson, ""}, step{"02", "retired", byOther, ""}),
	"harness is misspelt":                slip("\n  author: "+person+"\n  harnes: claude", "", "it has harnes"),
	"harness is outside source":          slip(byPerson, "harness: claude\n", "harness must be in source"),
	"A model is named without a harness": slip(byPerson+"\n  model: claude-opus-5-5", "", "a model and no harness"),
	"harness is empty":                   slip(byPerson+"\n  harness: \"\"", "", "harness must not be empty"),
	"An act carries a note": func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byHarness, ""}, step{"02", "retired", byHarness, ""})
		f[files[1]] += "note: it stops at a hundred results\n"
		r := valid(t, f)
		has(t, r, Warning, files[1], "does not define", "note")
		wantStanding(t, r.Versions[0], "retired")
	},
	"policy is misspelt": func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byHarness, ""}, step{"02", "standing", byHarness, ""})
		f[files[1]] += "polcy: https://example.com/policy\n"
		r := valid(t, f)
		onlyInvalid(t, r, files[1])
		has(t, r, Warning, files[1], "polcy")
		wantStanding(t, r.Versions[0], "trial")
	},
	"A harness returns in a new session": history("retired", -1,
		step{"01", "drafted", byHarness, ""}, step{"02", "trial", byHarness, ""}, step{"03", "retired", byHarness, ""}),
	"Another harness retires an undecided version": func(t *testing.T) {
		f, _ := sole(t, step{"01", "drafted", byHarness, ""}, step{"02", "retired", "\n  harness: other", ""})
		r := valid(t, f)
		for _, w := range list(r, Warning) {
			if !strings.Contains(w, "index.yaml") {
				t.Error(w)
			}
		}
		wantStanding(t, r.Versions[0], "retired")
	},
	"A colleague acts by hand": func(t *testing.T) {
		f, _ := sole(t, step{"01", "trial", byOther, ""}, step{"02", "drafted", byHarness, ""})
		r := valid(t, f)
		onlyInvalid(t, r) // a harness's act may follow, so it was no decision
		wantStanding(t, r.Versions[0], "drafted")
	},
	"A colleague contributes a skill": func(t *testing.T) {
		history("trial", -1, step{"01", "trial", byOther, ""})(t)
		history("trial", 1, step{"01", "trial", byOther, ""}, step{"02", "standing", byOther, ""})(t)
	},
	"A workspace is handed over": func(t *testing.T) {
		f := workspace(t)
		f["technes.yaml"] = strings.Replace(f["technes.yaml"], person, "https://example.com/colleague", 1)
		f.put("a", 1, empty+adapted(published))
		wantStanding(t, valid(t, f).Versions[0], "")
	},
	"The person's URI changes": func(t *testing.T) {
		history("standing", -1, step{"01", "standing", byPerson, ""})(t)
		history("", 0, step{"01", "standing", "\n  author: https://github.com/renamed", ""})(t)
	},
	"person is edited after a decision": func(t *testing.T) {
		f, files := sole(t, step{"01", "standing", byPerson, ""})
		f["technes.yaml"] = strings.Replace(f["technes.yaml"], person, "https://example.com/colleague", 1)
		r := check(t, f.write(t))
		only(t, r, Breach)
		onlyInvalid(t, r, files[0])
	},
	"A workspace holds an invalid act": history("standing", 1,
		step{"01", "standing", byPerson, ""}, step{"02", "retired", byHarness, ""}),
	"A harness approves its own version": history("", 0,
		step{"01", "standing", byHarness, ""}),
	"Several decisions came before": func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byPerson, ""}, step{"02", "standing", byPerson, ""}, step{"03", "retired", byHarness, ""})
		decision := strings.TrimSuffix(filepath.Base(files[1]), ".yaml")
		onlyInvalid(t, check(t, f.write(t)), files[2], decision)
	},
	"An act has no timestamp": func(t *testing.T) {
		f, files := malformed(t)
		r := check(t, f.write(t))
		only(t, r, Breach, files[1], "timestamp is missing")
		wantStanding(t, r.Versions[0], "standing")
	},
	"A malformed file is removed": func(t *testing.T) {
		f, files := malformed(t)
		delete(f, files[1])
		wantStanding(t, valid(t, f).Versions[0], "standing")
	},
	"A clock was a year ahead": func(t *testing.T) {
		f, files := sole(t, step{"01", "standing", byPerson, ""}, step{"02", "retired", byPerson, ""})
		f[files[0]] = strings.Replace(f[files[0]], "timestamp: 2026", "timestamp: 2027", 1)
		r := check(t, f.write(t))
		only(t, r, Breach, files[0], "more than 24 hours")
		wantStanding(t, r.Versions[0], "retired")
	},
	"A standing version is edited": func(t *testing.T) {
		f, files := edited(t)
		r := check(t, f.write(t))
		only(t, r, Breach, files[0], "digest")
		wantStanding(t, r.Versions[0], "")
	},
	"The files are restored": func(t *testing.T) {
		f, _ := edited(t)
		f["skills/a/v1/a/SKILL.md"] = skillMD("a")
		wantStanding(t, valid(t, f).Versions[0], "standing")
	},
	"An edited version is put on trial": func(t *testing.T) {
		f, files := edited(t)
		f.act("2026-12-02T10:00:00Z", 9, f.ref("a/v1/a"), "trial", byHarness, "")
		r := check(t, f.write(t))
		only(t, r, Breach, files[0], "digest")
		wantStanding(t, r.Versions[0], "trial")
	},
	"A retired skill is looked up": func(t *testing.T) {
		f, _ := sole(t, step{"01", "retired", byPerson, ""})
		v := valid(t, f).Versions[0]
		wantStanding(t, v, "retired")
		if v.Digest == nil {
			t.Error("no digest for a retired version")
		}
	},
}

// malformed is a standing version with a later act that has no timestamp.
func malformed(t *testing.T) (tree, []string) {
	t.Helper()
	f, files := sole(t, step{"01", "standing", byPerson, ""}, step{"02", "retired", byPerson, ""})
	f[files[1]] = strings.Replace(f[files[1]], "timestamp: 2026-12-02T10:00:00Z\n", "", 1)
	return f, files
}

// edited is a version that was changed after it was made standing.
func edited(t *testing.T) (tree, []string) {
	t.Helper()
	f, files := sole(t, step{"01", "standing", byPerson, ""})
	f["skills/a/v1/a/SKILL.md"] += "And this.\n"
	return f, files
}

// undeclared is a workspace whose one skill doesn't declare the profile, with
// an act that names it.
func undeclared(t *testing.T) (tree, []string) {
	t.Helper()
	f := workspace(t)
	f.put("a", 1, empty)
	f["skills/a/v1/a/SKILL.md"] = "---\nname: a\ndescription: A.\n---\n"
	return f, []string{f.act("2026-12-01T10:00:00Z", 1, f.ref("a/v1/a"), "standing", byPerson, "")}
}

// faulty checks that a harness's act with something replaced is a breach, and
// gives no standing.
func faulty(old, with, breach string) func(*testing.T) {
	return func(t *testing.T) {
		f, files := sole(t, step{"01", "trial", byHarness, ""})
		if !strings.Contains(f[files[0]], old) {
			t.Fatal("nothing to replace")
		}
		f[files[0]] = strings.Replace(f[files[0]], old, with, 1)
		r := check(t, f.write(t))
		only(t, r, Breach, files[0], breach)
		wantStanding(t, r.Versions[0], "")
	}
}

// lateMerge is an indexed workspace with an act added to its sealed month.
func lateMerge(t *testing.T) (tree, string) {
	t.Helper()
	f, _, _ := indexed(t)
	return f, f.act("2026-10-07T10:00:00Z", 9, f.ref("a/v1/a"), "trial", byHarness, "")
}

// opaque checks that a reference is accepted whatever it names.
func opaque(ref string) func(*testing.T) {
	return func(t *testing.T) {
		only(t, alone(t, "rests_on:\n  - "+ref+"\ndrawn_from:\n  - "+ref+"\n"), Breach)
	}
}

// from checks that a v1 with these origins is valid.
func from(origins string) func(*testing.T) {
	return func(t *testing.T) {
		f := workspace(t)
		f.put("a", 1, empty+origins)
		if v := valid(t, f).Versions[0]; len(v.AdaptedFrom) == 0 {
			t.Error("no origin in the report")
		}
	}
}

// changed checks that changing a file after an act named the version shows.
func changed(t *testing.T, file, data string) {
	t.Helper()
	f, files := sole(t, step{"01", "trial", byHarness, ""})
	f["skills/a/v1/a/"+file] = data
	only(t, check(t, f.write(t)), Breach, files[0], "digest")
}

func TestScenarios(t *testing.T) {
	for title, f := range scenarios {
		t.Run(title, f)
	}
}

// Every scenario in the specs is tested or has a reason not to be.
func TestScenariosAreAccountedFor(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "openspec", "specs", "*", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	// A change that isn't archived yet holds scenarios of its own.
	changes, err := filepath.Glob(filepath.Join("..", "..", "..", "openspec", "changes", "*", "specs", "*", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, changes...)
	if len(files) == 0 {
		t.Skip("the specs are not here")
	}
	found := map[string]bool{}
	for _, file := range files {
		if filepath.Base(filepath.Dir(file)) == "version-readiness" {
			continue // about how the validator is made
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`(?m)^#### Scenario: (.+)$`).FindAllStringSubmatch(string(data), -1) {
			title := m[1]
			found[title] = true
			if _, skipped := outOfReach[title]; (scenarios[title] != nil) == skipped {
				t.Errorf("%s: %q must be in one of scenarios and outOfReach", file, title)
			}
		}
	}
	for title := range scenarios {
		if !found[title] {
			t.Errorf("%q is in no spec", title)
		}
	}
	for title := range outOfReach {
		if !found[title] {
			t.Errorf("%q is in no spec", title)
		}
	}
}
