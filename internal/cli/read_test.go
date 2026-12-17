package cli

import (
	"strings"
	"testing"

	"github.com/nodelogicau/technes-cli/internal/validate"
)

// raw puts an act in place by hand, as a merge would, and gives its id.
func (e *env) raw(n, ref, standing, source string) string {
	e.t.Helper()
	ms := e.now.UnixMilli()
	hex := []byte("000000000000")
	for i := 11; i >= 0; i-- {
		hex[i] = "0123456789abcdef"[ms&15]
		ms >>= 4
	}
	id := "act_" + string(hex[:8]) + "-" + string(hex[8:]) + "-7000-8000-00000000000" + n
	write(e.t, e.path("acts/"+e.now.Format("2006-01")+"/"+id+".yaml"),
		"id: "+id+"\ntype: act\nskill: "+ref+"\nstanding: "+standing+"\n"+source+"timestamp: "+e.now.Format("2006-01-02T15:04:05Z")+"\n")
	e.tick()
	return id
}

func (e *env) ref(version string) string {
	e.t.Helper()
	w, err := validate.Open(e.root, e.now, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	v := w.Find(version)
	return v.Skill + "@" + *v.Digest
}

const byHarness = "source:\n  author: " + ada + "\n  harness: claude\n"

// --- reading ---

func TestANewVersionIsOnTrial(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	e.draft("search-web", "Do it better.")
	e.decide("standing\n", "search-web/v2")
	e.draft("search-web", "Do it best.")
	e.inOK("trial", "search-web/v3")
	e.tick()
	out := e.inOK("list")
	inOrder(t, out, "v2   standing (standing practice)", "v3   trial")
	hasNot(t, out, "v1", "stale")
	has(t, e.inOK("list", "--all"), "v1   drafted")

	m := object(t, e.inOK("list", "--json"))
	if at(m, "skills", 0, "standing_version") != "search-web/v2" || at(m, "skills", 0, "versions", 1, "standing") != "trial" {
		t.Error(m)
	}
	has(t, e.inOK("show", "search-web"), "search-web/v2: standing", "newer version, search-web/v3: trial")
}

func TestVersionsAreInNumberOrder(t *testing.T) {
	e := newEnv(t)
	e.init()
	for i := range 11 {
		e.draft("a", strings.Repeat("x", i+1))
	}
	inOrder(t, e.inOK("list"), "v1 ", "v2 ", "v9 ", "v10 ", "v11 ")
	has(t, e.inOK("show", "a"), "a/v11: drafted")
	e.clean()
}

func TestTheFilesChangedAfterTheDecision(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.", c1)
	e.decide("standing\n", "search-web/v1")
	file := e.path("skills/search-web/v1/search-web/SKILL.md")
	write(t, file, read(t, file)+"And this.\n")
	has(t, e.inOK("list"), "v1   no standing", "files changed since "+ada+" approved it")
	has(t, e.inOK("show", "search-web"), "no standing", "files have changed since", "hasn't decided about these")
	e.refused([]string{"trial", "search-web/v1", "--on-request"}, "have changed", "put them back")
	has(t, e.inOK("show", "search-web", "--history"), "[about other files]")
}

func TestAHarnessRecordedTheClaimAndThePersonApprovedTheSkill(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.", c1)
	e.decide("standing\n", "search-web/v1")
	out := e.inOK("show", "search-web")
	inOrder(t, out, "\nReasons\n", c1+" still stands", "Statement 1.", "Claim recorded by "+ada+" with claude", "\nDecision\n", ada+" approved it on 2026-12-14 09:01 UTC.")
	hasNot(t, out[strings.Index(out, "\nDecision\n"):], "claude")

	m := object(t, e.inOK("show", "search-web", "--json"))
	if at(m, "reasons", 0, "recorded_by", "harness") != "claude" || at(m, "decision", "by", "author") != ada || at(m, "decision", "by", "harness") != nil {
		t.Error(m)
	}
	if at(m, "history") != nil {
		t.Error("a history that nobody asked for")
	}
}

func TestNobodyHasDecided(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	e.inOK("trial", "search-web/v1")
	e.tick()
	has(t, e.inOK("show", "search-web"), ada+" hasn't decided about it. "+ada+" with claude put it on trial on")
	if m := object(t, e.inOK("show", "search-web", "--json")); at(m, "decision") != nil || at(m, "standing_given_by", "by", "harness") != "claude" {
		t.Error(m)
	}
}

func TestADecisionUnderAPolicy(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.")
	e.raw("1", e.ref("a/v1"), "standing", "policy: https://example.com/policy\n"+byHarness)
	has(t, e.inOK("show", "a"), "a/v1: standing", "approved it on", "under the policy https://example.com/policy")
	e.refused([]string{"retire", "a/v1"}, "only they change that")
}

func TestAnActHadNoEffect(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.")
	e.decide("standing\n", "a/v1")
	w, _ := validate.Open(e.root, e.now, nil)
	decision := w.Find("a/v1").Decision.ID
	id := e.raw("1", e.ref("a/v1"), "trial", byHarness)
	out := e.inOK("show", "a", "--history")
	inOrder(t, out, "a/v1: standing", "History", "drafted", "standing by", "[decision]", "trial", "[invalid: it follows the person's decision "+decision, id)
	m := object(t, e.inOK("show", "a", "--history", "--json"))
	if at(m, "history", "acts", 2, "valid") != false || at(m, "history", "acts", 1, "decision") != true || at(m, "history", "acts", 0, "by", "model") != "a-model" {
		t.Error(m)
	}
}

func TestTheLineage(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.inOK("draft", e.source("a", "One."), "--no-claims", "--no-episodes", "--adapted-from", "https://example.com/original")
	e.tick()
	e.draft("a", "Two.")
	e.draft("a", "Three.")
	inOrder(t, e.inOK("show", "a", "--history"), "Came from", "a/v2: drafted", "a/v1: drafted", "adapted from https://example.com/original")

	file := e.path("skills/a/v1/a/SKILL.md")
	write(t, file, read(t, file)+"x")
	out := e.inOK("show", "a", "--history")
	has(t, out, "a/v2: drafted", "Stopped at a/v1/a@sha256:", "which a/v2 names: the files there now are not those that were superseded")
	hasNot(t, out, "a/v1: ")
}

// --- staleness ---

// approved is a workspace with one standing skill that rests on some claims.
func approved(t *testing.T, name string, claims ...string) *env {
	e := newEnv(t)
	e.init()
	e.draft(name, "Do it.", claims...)
	e.decide("standing\n", name+"/v1")
	return e
}

func TestOneReasonOfTwoIsWithdrawn(t *testing.T) {
	e := approved(t, "edit-doc-tables", c1, c2)
	e.retract(c2, "2026-12-14T10:00:00Z", "The cause was a page width.")
	before := snapshot(t, e.root)
	out := e.inOK("stale")
	inOrder(t, out, c2+" was withdrawn on 2026-12-14 10:00 UTC: The cause was a page width.", "Replaced by: "+c3,
		"The skill edit-doc-tables/v1 rests on that claim", "Of its 2 reasons, 1 still stands", "Still stands: "+c1, "Statement 1.",
		ada+" approved it on 2026-12-14 09:01 UTC.", "Whether to keep, change or retire it is for "+ada+" to decide")
	hasNot(t, out, "after the reason")
	has(t, e.inOK("list"), "standing (standing practice), stale: a reason was withdrawn")
	same(t, before, snapshot(t, e.root))

	m := object(t, e.inOK("stale", "--json"))
	if at(m, "stale", 0, "withdrawn", 0, "ref") != c2 || at(m, "stale", 0, "remaining", 0, "status") != "stands" ||
		at(m, "stale", 0, "standing") != "standing" || at(m, "stale", 0, "approved_after_withdrawal") != false || at(m, "unchecked", "count") != 0.0 {
		t.Error(m)
	}
}

func TestTheSupersededVersionsReasonIsWithdrawn(t *testing.T) {
	e := approved(t, "a", c1)
	e.draft("a", "Two.", c2)
	e.decide("standing\n", "a/v2")
	e.decide("retired\n", "a/v1")
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	has(t, e.inOK("stale"), "No reason was found withdrawn.")
	out := e.inOK("stale", "--all")
	has(t, out, "The skill a/v1 rests")
	hasNot(t, out, "a/v2")
}

func TestAReportIsRead(t *testing.T) {
	e := approved(t, "add-axion-release", c1)
	e.retract(c1, "2026-12-14T10:00:00Z", "1.22.0 ships a\npatched library.")
	out := e.inOK("stale")
	first, rest, _ := strings.Cut(out, "\n")
	has(t, first, c1, "1.22.0 ships a patched library.")
	hasNot(t, first, "add-axion-release")
	has(t, rest, "add-axion-release/v1", "It was the only reason given.")
	for _, advice := range []string{"should", "recommend", "you could"} {
		hasNot(t, out, advice)
	}
}

func TestTheClaimWasWithdrawnBeforeTheApproval(t *testing.T) {
	e := approved(t, "a", c1)
	e.retract(c1, "2026-12-14T08:55:00Z", "Gone.")
	has(t, e.inOK("stale"), "approved it on 2026-12-14 09:01 UTC, after the reason had been withdrawn.")
	if m := object(t, e.inOK("stale", "--json")); at(m, "stale", 0, "approved_after_withdrawal") != true {
		t.Error(m)
	}
}

func TestParticularsIsntInstalled(t *testing.T) {
	e := approved(t, "a", c1, c2)
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	t.Setenv("PATH", t.TempDir())
	has(t, e.inOK("stale"), "No reason was found withdrawn.", "2 reasons couldn't be checked: the particulars command isn't installed.")
	has(t, e.inOK("list"), "2 reasons couldn't be checked")
	has(t, e.inOK("show", "a"), c1+" is unresolved")
}

func TestParticularsDoesntGiveTheReason(t *testing.T) {
	e := approved(t, "a", c1)
	e.claims.NoShow = true
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	out := e.inOK("stale")
	has(t, out, c1+" was withdrawn. The reason isn't available: the installed particulars doesn't give it", "Replaced by: "+c3, "The skill a/v1", "by then isn't known")
	hasNot(t, out, "Gone.")
	if m := object(t, e.inOK("stale", "--json")); at(m, "stale", 0, "approved_after_withdrawal") != nil {
		t.Error(m)
	}
	has(t, e.inOK("show", "a"), "Who recorded the claim isn't known")
}

func TestTheSkillRestsOnARetractedSynthesis(t *testing.T) {
	s1 := synthesis(1)
	for _, older := range []bool{false, true} {
		e := newEnv(t)
		e.claims.Claims[s1] = map[string]any{
			"id": s1, "type": "synthesis", "content": "The two reports agree.", "timestamp": "2026-12-01T00:00:00Z",
			"source": map[string]any{"author": ada, "harness": "claude"}, "retracted": false,
		}
		e.init()
		e.draft("a", "Do it.", s1, c1)
		e.decide("standing\n", "a/v1")
		e.claims.NoShow = older
		e.retract(s1, "2026-12-14T10:00:00Z", "A third report disagrees.")
		out := e.inOK("stale")
		if older {
			has(t, out, s1+" was withdrawn. The reason isn't available", "The skill a/v1")
			has(t, e.inOK("show", "a"), "Who recorded the synthesis isn't known")
			continue
		}
		inOrder(t, out, s1+" was withdrawn on 2026-12-14 10:00 UTC: A third report disagrees.", "It said: The two reports agree.", "The skill a/v1 rests on that synthesis.")
		e.retract(c1, "2026-12-14T11:00:00Z", "Also gone.")
		has(t, e.inOK("stale"), "The skill a/v1 rests on those reasons.")
		has(t, e.inOK("show", "a"), "Synthesis recorded by "+ada+" with claude", "Claim recorded by "+ada+" with claude")
		if got := e.looked(); len(got) == 0 || got[0] != "practice [show "+s1+" --json]" {
			t.Errorf("particulars was run as %q", got)
		}
	}
}

func TestTheClaimIsInAnotherWorkspace(t *testing.T) {
	e := approved(t, "a", claim(99), c1)
	has(t, e.inOK("stale"), "No reason was found withdrawn.", "1 reason couldn't be checked: particulars has no such claim in its workspace.")
	e.claims.Fail = 5
	e.save()
	has(t, e.inOK("stale"), "2 reasons couldn't be checked: particulars found no workspace of claims")
}

func TestARedactedClaimIsUnavailable(t *testing.T) {
	e := approved(t, "a", c1)
	e.claims.Claims[c1]["redacted"] = map[string]any{"reason": "private"}
	e.save()
	has(t, e.inOK("stale"), "No reason was found withdrawn.", "1 reason couldn't be checked: its content was redacted.")
	has(t, e.inOK("show", "a"), c1+" is unavailable")
}

func TestOnlyClaimIdsAreLookedUp(t *testing.T) {
	e := newEnv(t)
	e.init()
	for i, ref := range []string{"https://example.com/claim", "--help", "clm_nonsense", c1 + "x", "$(touch x)", strings.ToUpper(c1), "syn_nonsense", "syn_" + c1[4:] + "x", "par_" + c1[4:]} {
		e.inOK("draft", e.source("s"+string(rune('a'+i)), "x"), "--rests-on="+ref, "--rests-on="+c1, "--no-episodes")
		e.tick()
	}
	has(t, e.inOK("stale", "--all"), "9 reasons couldn't be checked: it isn't a particulars claim or synthesis id")
	if got := e.looked(); len(got) != 1 || got[0] != "practice [show "+c1+" --json]" {
		t.Errorf("particulars was run as %q", got) // once, and from the workspace
	}
}

func TestWhereTheClaimsAre(t *testing.T) {
	e := approved(t, "a", c1)
	flag, env := t.TempDir(), t.TempDir()
	e.vars["TECHNES_CLAIMS"] = env
	e.inOK("stale")
	e.inOK("stale", "--claims", flag)
	got := e.looked()
	has(t, got[len(got)-2], "--workspace "+env+"]")
	has(t, got[len(got)-1], "--workspace "+flag+"]")
}

// Text from a claim can't write over a terminal.
func TestControlCharactersAreShown(t *testing.T) {
	e := approved(t, "a", c1)
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.\x1b[2K\u202eevil")
	out := e.inOK("stale")
	hasNot(t, out, "\x1b", "\u202e")
	has(t, out, `\u{1b}[2K\u{202e}evil`)
}
