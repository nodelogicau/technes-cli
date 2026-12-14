package validate

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The examples in testdata are the README's own text. testdata/profile holds the
// README and specs of technes/0.1, copied from the technes repository.
func TestExamplesAreTheReadmes(t *testing.T) {
	text, err := os.ReadFile("testdata/profile/README.md")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("testdata/readme/*")
	if err != nil || len(files) == 0 {
		t.Fatal("no examples", err)
	}
	for _, f := range files {
		if !strings.Contains(string(text), "\n"+readme(t, filepath.Base(f))+"```") {
			t.Errorf("%s is not in the README", f)
		}
	}
}

func TestReadmeSkill(t *testing.T) {
	root := tree{"SKILL.md": readme(t, "SKILL.md"), "technes.yaml": readme(t, "v1.yaml")}.writeAs(t, "search-web")
	r := check(t, root)
	only(t, r, Breach)
	only(t, r, Warning)
	const want = "sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813"
	if d := r.Versions[0].Digest; d == nil || *d != want {
		t.Errorf("digest %v, want %s", d, want)
	}
	f := tree{"skills/a/SKILL.md": readme(t, "SKILL.md"), "skills/a/technes.yaml": readme(t, "v1.yaml")}
	if f.ref("a") != "a@"+want {
		t.Error("the tests' own digest is wrong")
	}
}

// The second version, both acts, the workspace file and the root index.
func TestReadmeWorkspace(t *testing.T) {
	f := workspace(t)
	for v, reasons := range map[string]string{"v1": "v1.yaml", "v2": "v2.yaml"} {
		f["skills/search-web/"+v+"/search-web/SKILL.md"] = readme(t, "SKILL.md")
		f["skills/search-web/"+v+"/search-web/technes.yaml"] = readme(t, reasons)
	}
	f["acts/2026-12/act_01a254ee-fa17-7dda-b6d6-d7ea8f4d3e27.yaml"] = readme(t, "act.yaml")
	f["acts/2026-12/act_01a2697b-6fc3-7c78-928d-fe8bf2d7d40f.yaml"] = readme(t, "policy-act.yaml")
	r := check(t, f.write(t))
	only(t, r, Breach)
	wantStanding(t, version(t, r, "search-web/v1/search-web"), "standing")
	v2 := version(t, r, "search-web/v2/search-web")
	wantStanding(t, v2, "")
	if len(v2.Supersedes) != 1 || !strings.HasPrefix(v2.Supersedes[0], "search-web/v1/search-web@sha256:7455bd") {
		t.Errorf("supersedes %v", v2.Supersedes)
	}
	has(t, r, Warning, "index.yaml", "there is no index")
	has(t, r, Warning, "skills/search-web/v2/search-web", "names this version's digest")
}

// The root index as printed lists a sealed month, and the three acts of the
// layout. Two of those are not printed, and are as the index says.
func TestReadmeIndex(t *testing.T) {
	f := workspace(t)
	f["skills/search-web/v1/search-web/SKILL.md"] = readme(t, "SKILL.md")
	f["skills/search-web/v1/search-web/technes.yaml"] = readme(t, "v1.yaml")
	f["acts/2026-12/act_01a254ee-fa17-7dda-b6d6-d7ea8f4d3e27.yaml"] = readme(t, "act.yaml")
	ref := f.ref("search-web/v1/search-web")
	for _, a := range [][3]string{
		{"act_01a24429-f89e-7160-9ac3-55266f03675a", "drafted", "2026-12-05T03:05:31Z"},
		{"act_01a2442a-71d7-73d9-a344-5bb31738f7d9", "trial", "2026-12-05T03:06:02Z"},
	} {
		f["acts/2026-12/"+a[0]+".yaml"] = "id: " + a[0] + "\ntype: act\nskill: " + ref + "\nstanding: " + a[1] + "\nsource:" + byHarness + "\ntimestamp: " + a[2] + "\n"
	}
	entries := ""
	for i := range 14 {
		entries += f.entryOf(f.act("2026-10-09T10:00:00Z", i, f.ref("search-web/v1/search-web"), "trial", byHarness, ""))
	}
	f["index.yaml"] = readme(t, "index.yaml")
	// The segment is printed with an elided entry, which stands for these.
	elided := "  - id: act_…\n    …\n"
	if !strings.HasSuffix(readme(t, "segment.yaml"), elided) {
		t.Fatal("the example has changed")
	}
	f["index/2026-10.yaml"] = strings.TrimSuffix(readme(t, "segment.yaml"), elided) + entries
	r := check(t, f.write(t))
	only(t, r, Breach)
	only(t, r, Warning)
}

func TestReadmeRenameMergeAdapt(t *testing.T) {
	f := workspace(t)
	v1 := f.put("search-web", 1, empty)
	v2 := f.put("search-web", 2, empty+"supersedes: "+v1+"\n")
	v3 := f.put("search-web", 3, empty+"supersedes: "+v2+"\n")
	n1 := f.put("search-news", 1, empty)
	n2 := f.put("search-news", 2, empty+"supersedes: "+n1+"\n")
	digestOf := func(ref string) string { return strings.Split(ref, "@sha256:")[1] }
	f.put("web-search", 1, strings.Replace(readme(t, "renamed.yaml"), "…", digestOf(v3), 1))
	merged := strings.Replace(readme(t, "merged.yaml"), "…", digestOf(v3), 1)
	f.put("search-web", 4, strings.Replace(merged, "…", digestOf(n2), 1))
	f.put("search-papers", 1, strings.Replace(readme(t, "adapted.yaml"), "…", strings.Repeat("0", 64), 1))
	r := check(t, f.write(t))
	only(t, r, Breach)
	if got := version(t, r, "search-web/v4/search-web").Supersedes; len(got) != 2 {
		t.Errorf("supersedes %v", got)
	}
	if got := version(t, r, "search-papers/v1/search-papers").AdaptedFrom; len(got) != 1 {
		t.Errorf("adapted_from %v", got)
	}
}

func TestReadmeSource(t *testing.T) {
	f := workspace(t)
	ref := f.put("a", 1, empty)
	a := f.act("2026-12-05T00:00:00Z", 1, ref, "trial", "", "")
	f[a] = strings.Replace(f[a], "source:\n", readme(t, "source.yaml"), 1)
	r := check(t, f.write(t))
	only(t, r, Breach)
	wantStanding(t, version(t, r, "a/v1/a"), "trial")
}

// The digest lines printed for v1 are those of its files, and hash to its digest.
func TestReadmeDigestLines(t *testing.T) {
	lines := readme(t, "lines.txt")
	want := fmt.Sprintf("sha256:%x SKILL.md\nsha256:%x technes.yaml\n",
		sha256.Sum256([]byte(readme(t, "SKILL.md"))), sha256.Sum256([]byte(readme(t, "v1.yaml"))))
	if lines != want {
		t.Errorf("got %s, want %s", want, lines)
	}
	if d := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(lines))); !strings.Contains(readme(t, "act.yaml"), "@"+d+"\n") {
		t.Errorf("the lines hash to %s, which the act does not name", d)
	}
}
