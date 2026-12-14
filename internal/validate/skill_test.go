package validate

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const body = "---\n\nDo it.\n"

// agentCases are ordinary Agent Skills, in a directory called my-skill unless
// dir says otherwise. refDiffers marks those skills-ref judges the other way.
var agentCases = []struct {
	name, dir, file, skill string
	breach, warning        string // empty when there is none
	refDiffers             bool
}{
	{name: "minimal", skill: "---\nname: my-skill\ndescription: A.\n" + body},
	{name: "every field", skill: "---\nname: my-skill\ndescription: A.\nlicense: MIT\ncompatibility: Any\nallowed-tools: Bash(jq:*) Read\nmetadata:\n  a: \"1.0\"\n" + body},
	{name: "no frontmatter", skill: "# Hello\n", breach: "must start with frontmatter"},
	{name: "not closed", skill: "---\nname: my-skill\n", breach: "not closed"},
	{name: "not YAML", skill: "---\nname: [\n" + body, breach: "not YAML"},
	{name: "not a mapping", skill: "---\n- a\n" + body, breach: "not a mapping"},
	{name: "key twice", skill: "---\nname: my-skill\nname: my-skill\ndescription: A.\n" + body, breach: "twice"},
	{name: "no name", skill: "---\ndescription: A.\n" + body, breach: "no name"},
	{name: "no description", skill: "---\nname: my-skill\n" + body, breach: "no description"},
	{name: "empty description", skill: "---\nname: my-skill\ndescription: \"\"\n" + body, breach: "description must be text"},
	{name: "longest description", skill: "---\nname: my-skill\ndescription: " + strings.Repeat("é", 1024) + "\n" + body},
	{name: "long description", skill: "---\nname: my-skill\ndescription: " + strings.Repeat("x", 1025) + "\n" + body, breach: "1025 characters"},
	{name: "long compatibility", skill: "---\nname: my-skill\ndescription: A.\ncompatibility: " + strings.Repeat("x", 501) + "\n" + body, breach: "501 characters"},
	{name: "unknown field", skill: "---\nname: my-skill\ndescription: A.\nversion: 2\n" + body, warning: "does not define: version", refDiffers: true},
	{name: "longest name", dir: strings.Repeat("a", 64), skill: "---\nname: " + strings.Repeat("a", 64) + "\ndescription: A.\n" + body},
	{name: "long name", dir: strings.Repeat("a", 65), skill: "---\nname: " + strings.Repeat("a", 65) + "\ndescription: A.\n" + body, breach: "65 characters"},
	{name: "uppercase", dir: "My-skill", skill: "---\nname: My-skill\ndescription: A.\n" + body, breach: "lowercase"},
	{name: "underscore", dir: "my_skill", skill: "---\nname: my_skill\ndescription: A.\n" + body, breach: "lowercase"},
	{name: "leading hyphen", dir: "-a", skill: "---\nname: -a\ndescription: A.\n" + body, breach: "hyphen"},
	{name: "two hyphens", dir: "a--b", skill: "---\nname: a--b\ndescription: A.\n" + body, breach: "hyphen"},
	{name: "other directory", dir: "other", skill: "---\nname: my-skill\ndescription: A.\n" + body, breach: "name of its directory"},
	{name: "lowercase file", file: "skill.md", skill: "---\nname: my-skill\ndescription: A.\n" + body, refDiffers: true, breach: "no SKILL.md"},
	{name: "digits only", dir: "123", skill: "---\nname: 123\ndescription: A.\n" + body},
	{name: "other alphabet", dir: "навык", skill: "---\nname: навык\ndescription: A.\n" + body},

	{name: "empty compatibility", skill: "---\nname: my-skill\ndescription: A.\ncompatibility: \"\"\n" + body, breach: "compatibility must be text", refDiffers: true},
	{name: "metadata number", skill: "---\nname: my-skill\ndescription: A.\nmetadata:\n  version: 1.0\n" + body, breach: "metadata.version must be a string", refDiffers: true},
	{name: "metadata text", skill: "---\nname: my-skill\ndescription: A.\nmetadata: none\n" + body, breach: "metadata is not a mapping", refDiffers: true},
	{name: "flow mapping", skill: "---\nname: my-skill\ndescription: A.\nmetadata: {a: b}\n" + body, refDiffers: true},
	{name: "three hyphens in text", skill: "---\ndescription: one --- two\nname: my-skill\n" + body, refDiffers: true},
}

func TestAgentSkill(t *testing.T) {
	ref := skillsRef()
	if ref == "" {
		t.Log("skills-ref is not installed, so agreement with it is not tested")
	}
	for _, c := range agentCases {
		t.Run(c.name, func(t *testing.T) {
			dir := c.dir
			if dir == "" {
				dir = "my-skill"
			}
			root := tree{"SKILL.md": c.skill}.writeAs(t, dir)
			checked := root
			if c.file != "" {
				// On its own it would not be taken for a skill, so it is a version.
				f, at := workspace(t), "skills/"+dir+"/v1/"+dir
				f[at+"/"+c.file], f[at+"/technes.yaml"] = c.skill, empty
				checked = f.write(t)
				root = filepath.Join(checked, filepath.FromSlash(at))
			}
			r := check(t, checked)
			if c.warning != "" {
				only(t, r, Warning, "SKILL.md [The Skill]", c.warning)
			}
			if c.breach == "" {
				only(t, r, Breach)
			} else {
				only(t, r, Breach, "SKILL.md [The Skill]", c.breach)
			}
			if ref == "" {
				return
			}
			out, err := exec.Command(ref, "validate", root).CombinedOutput()
			if _, failed := err.(*exec.ExitError); err != nil && !failed {
				t.Fatal(err)
			}
			if agrees := (err == nil) == r.Valid; agrees == c.refDiffers {
				t.Errorf("valid is %v here, and skills-ref says:\n%s", r.Valid, out)
			}
		})
	}
}

// skillsRef finds skills-ref: in $SKILLS_REF, or beside the module.
func skillsRef() string {
	p := os.Getenv("SKILLS_REF")
	if p == "" {
		p = "../../../venv/bin/skills-ref"
	}
	p, err := filepath.Abs(p)
	if err != nil {
		return ""
	}
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// The README's own example is valid to skills-ref too.
func TestReadmeSkillAgrees(t *testing.T) {
	ref := skillsRef()
	if ref == "" {
		t.Skip("skills-ref is not installed")
	}
	root := tree{"SKILL.md": readme(t, "SKILL.md"), "technes.yaml": readme(t, "v1.yaml")}.writeAs(t, "search-web")
	if out, err := exec.Command(ref, "validate", root).CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, out)
	}
}

func TestOrdinarySkill(t *testing.T) {
	r := check(t, tree{"SKILL.md": agentCases[0].skill, "technes.yaml": "nothing: here\n"}.writeAs(t, "my-skill"))
	only(t, r, Breach)
	only(t, r, Warning, "does not declare the profile")
}

func TestDeclaration(t *testing.T) {
	for value, breach := range map[string]string{
		`"technes/0.1"`: "", `technes/0.1`: "", `0.1`: "metadata.technes", `"0.1"`: "metadata.technes", `technes/1`: "metadata.technes",
		`technes/0.01`: "metadata.technes", `technes/0.1.0`: "metadata.technes", ``: "metadata.technes", `[technes/0.1]`: "metadata.technes",
	} {
		skill := strings.Replace(skillMD("a"), `"technes/0.1"`, value, 1)
		r := check(t, tree{"SKILL.md": skill, "technes.yaml": empty}.writeAs(t, "a"))
		if breach == "" {
			only(t, r, Breach)
		} else {
			only(t, r, Breach, "SKILL.md [Declaration]", breach)
		}
	}
	later := strings.Replace(skillMD("a"), "0.1", "0.2", 1)
	noVerdict(t, tree{"SKILL.md": later}.writeAs(t, "a"), "technes/0.2")

	for value, later := range map[string]bool{
		"technes/0.1": false, "technes/0.0": false, "technes/0.2": true, "technes/0.10": true, "technes/1.0": true, "technes/10.0": true,
	} {
		if laterThanProfile(value) != later {
			t.Errorf("later(%s) is not %v", value, later)
		}
	}
}

func TestReasons(t *testing.T) {
	zeros := "@sha256:" + strings.Repeat("0", 64)
	for _, c := range []struct{ name, yaml, breach string }{
		{"empty lists", empty, ""},
		{"any order", "drawn_from: []\nrests_on: []\n", ""},
		{"unknown key", empty + "colour: blue\n", ""},
		{"comment", "# a note\n" + empty, ""},
		{"opaque strings", "rests_on: ['not a uri', 2026-12-08, no]\ndrawn_from: [a b]\n", ""},
		{"blank entry", "rests_on: []\ndrawn_from: [\" \"]\n", "entry 1 of drawn_from must not be empty"},
		{"standing key", empty + "standing: trial\n", "standing key"},
		{"nested key twice", empty + "other: {a: {b: 1, b: 2}}\n", "twice"},
		{"no rests_on", "drawn_from: []\n", "rests_on is missing"},
		{"no drawn_from", "rests_on: []\n", "drawn_from is missing"},
		{"null", "rests_on:\ndrawn_from: []\n", "rests_on must be a list, not null"},
		{"string", "rests_on: a\ndrawn_from: []\n", "rests_on must be a list, not string"},
		{"empty entry", "rests_on: [\"\"]\ndrawn_from: []\n", "entry 1 of rests_on must not be empty"},
		{"number entry", "rests_on: []\ndrawn_from: [a, 4821]\n", "entry 2 of drawn_from must be a string, not integer"},
		{"mapping entry", "rests_on: [{id: a}]\ndrawn_from: []\n", "not mapping"},
		{"workspace key", empty + "workspace: {}\n", "workspace key"},
		{"empty file", "", "is empty"},
		{"not a mapping", "- a\n", "not a mapping"},
		{"not YAML", "a: [\n", "not YAML"},
		{"two documents", empty + "---\n" + empty, "more than one"},
		{"key twice", empty + "rests_on: []\n", "twice"},
		{"adapted one", empty + "adapted_from: https://example.com/a\n", ""},
		{"adapted two", empty + "adapted_from: [a, b]\n", ""},
		{"adapted list of one", empty + "adapted_from: [a]\n", "two or more"},
		{"adapted none", empty + "adapted_from: []\n", "two or more"},
		{"adapted null", empty + "adapted_from:\n", "adapted_from must be a string, not null"},
		{"adapted number", empty + "adapted_from: 3\n", "adapted_from must be a string, not integer"},
		{"supersedes one", empty + "supersedes: b/v1/b" + zeros + "\n", ""},
		{"supersedes two", empty + "supersedes: [b/v1/b" + zeros + ", c/v12/c" + zeros + "]\n", ""},
		{"supersedes list of one", empty + "supersedes: [b/v1/b" + zeros + "]\n", "two or more"},
		{"supersedes twice", empty + "supersedes: [b/v1/b" + zeros + ", b/v1/b" + zeros + "]\n", "more than one version of b"},
		{"supersedes two of one", empty + "supersedes: [b/v1/b" + zeros + ", b/v2/b" + zeros + "]\n", "more than one version of b"},
		{"supersedes no digest", empty + "supersedes: b/v1/b\n", "not a version reference"},
		{"supersedes uppercase", empty + "supersedes: b/v1/b@sha256:" + strings.Repeat("A", 64) + "\n", "not a version reference"},
		{"supersedes v0", empty + "supersedes: b/v0/b" + zeros + "\n", "not a version reference"},
		{"supersedes v01", empty + "supersedes: b/v01/b" + zeros + "\n", "not a version reference"},
		{"supersedes two names", empty + "supersedes: b/v1/c" + zeros + "\n", "not a version reference"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := check(t, tree{"SKILL.md": skillMD("a"), "technes.yaml": c.yaml}.writeAs(t, "a"))
			if c.breach == "" {
				only(t, r, Breach)
			} else {
				only(t, r, Breach, "technes.yaml [", c.breach)
			}
		})
	}
}

func TestReasonsWarnings(t *testing.T) {
	zeros := "@sha256:" + strings.Repeat("0", 64)
	for yaml, want := range map[string]string{
		"drawn_from: []\nrests_on: []\n":                                   "order of the table",
		"rests_on: [c, c]\ndrawn_from: []\n":                               "more than once",
		empty + "adapted_from: [a, a]\n":                                   "more than once",
		empty + "supersedes: b/v1/b" + zeros + "\n":                        "unresolved",
		empty + "supersedes: [c/v1/c" + zeros + ", b/v1/b" + zeros + "]\n": "predecessor first",
		empty + "supersedes: [b/v1/b" + zeros + ", a/v1/a" + zeros + "]\n": "predecessor first",
	} {
		r := check(t, tree{"SKILL.md": skillMD("a"), "technes.yaml": yaml}.writeAs(t, "a"))
		only(t, r, Breach)
		has(t, r, Warning, "technes.yaml", want)
	}
}

func TestMissingFiles(t *testing.T) {
	only(t, check(t, tree{"SKILL.md": skillMD("a")}.writeAs(t, "a")), Breach, "technes.yaml", "no technes.yaml")
	f := workspace(t)
	f["skills/a/v1/a/technes.yaml"] = empty
	only(t, check(t, f.write(t)), Breach, "SKILL.md", "no SKILL.md")
}

func TestDigest(t *testing.T) {
	f := tree{}
	for _, p := range []string{"SKILL.md", "a", "a/b", "a-b", "a.b", ".hidden", "é", "𐀀", "ﬀ", "ds_store", "a/desktop.ini.md"} {
		if p != "a" {
			f["skills/x/"+p] = "text of " + p
		}
	}
	root := f.write(t)
	if err := os.MkdirAll(filepath.Join(root, "skills/x/empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	want := f.ref("x")
	for _, p := range []string{".DS_Store", "a/Thumbs.db", "empty/desktop.ini"} {
		if err := os.WriteFile(filepath.Join(root, "skills/x", p), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, problems, leftOut, err := digest(filepath.Join(root, "skills/x"))
	if len(leftOut) != 3 {
		t.Errorf("left out %v", leftOut)
	}
	if err != nil || len(problems) > 0 || "x@"+got != want {
		t.Errorf("got %s %v %v, want %s", got, problems, err, want)
	}
}

func TestGrantsAccess(t *testing.T) {
	for s, want := range map[string]bool{
		"https://ben:hunter2@example.com/log":            true,
		"https://example.com/log?a=1&token=x":            true,
		"https://b.s3.amazonaws.com/k?X-Amz-Signature=x": true,
		"https://example.com/log?sig=x@sha256:0":         true,
		"https://ben@example.com/log":                    false,
		"https://example.com/log?page=2":                 false,
		"https://example.com/tokens/signature":           false,
		"clm_01a24426-e78b-7e8e-8dbd-9d7381e74ef5":       false,
		"a note: ask me?token=1":                         false,
		"https://example.com/%zz":                        false,
	} {
		if got := grantsAccess(s); got != want {
			t.Errorf("%s: %v", s, got)
		}
	}
}

func TestNoDigest(t *testing.T) {
	f := tree{"SKILL.md": skillMD("a"), "technes.yaml": empty}
	root := f.writeAs(t, "a")
	if err := os.Symlink("SKILL.md", filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	r := check(t, root)
	only(t, r, Breach, "link", "symbolic link")
	if r.Versions[0].Digest != nil {
		t.Error("it has a digest")
	}
	if runtime.GOOS == "windows" {
		return // it has no file names with a line feed
	}
	f["a\nb"] = "x"
	only(t, check(t, f.writeAs(t, "a")), Breach, "line feed")
}
