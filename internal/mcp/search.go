package mcp

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/technes-cli/internal/validate"
)

const (
	// maxFound is the most skills that a query gives.
	maxFound = 10
	// minWord is the fewest characters of a word that is searched for. A shorter
	// one would begin too many others.
	minWord = 3
)

// common are words that say nothing about which skill is meant.
var common = []string{"the", "and", "for", "with", "when", "what", "that", "this", "you", "your", "from", "into"}

// words gives the distinct words of a text that a search compares.
func words(text string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) >= minWord && !slices.Contains(common, w) && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// score is 2 for each word of a query that a skill's name has, and 1 for each
// that its description has. A word matches one that it begins, or that begins
// it, so that "plan" finds "planning".
func score(query []string, name, description string) int {
	has := func(text []string, q string) bool {
		return slices.ContainsFunc(text, func(w string) bool { return strings.HasPrefix(w, q) || strings.HasPrefix(q, w) })
	}
	n, inName, inDescription := 0, words(name), words(description)
	for _, q := range query {
		if has(inName, q) {
			n += 2
		}
		if has(inDescription, q) {
			n++
		}
	}
	return n
}

// find answers the skill tool's query from what is served now, so a version on
// trial is searched only with Trial.
func (s *Server) find(query string) *sdk.CallToolResult {
	r, err := s.reader()
	if err != nil {
		return refusal(err)
	}
	versions := s.versions(r.Workspace)
	skills, err := serveAll(r.Workspace, versions)
	if err != nil {
		return refusal(err)
	}
	scores := map[*served]int{}
	paths := map[string]bool{}
	var found []*served
	q := words(query)
	for _, sk := range skills {
		if n := score(q, sk.name, description(sk.entry.Frontmatter)); n > 0 {
			scores[sk], paths[sk.skill] = n, true
			found = append(found, sk)
		}
	}
	text := func(s string) *sdk.CallToolResult {
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: s}}}
	}
	if len(found) == 0 {
		return text(fmt.Sprintf("No served skill matched, of %d served. A search compares words of at least %d letters with the skills' names and descriptions: other words for the same thing may match.", len(skills), minWord))
	}
	// Only the reasons of what matched are looked up.
	stale := staleSkills(r.StaleAmong(slices.DeleteFunc(versions, func(v *validate.Version) bool { return !paths[v.Skill] })))
	slices.SortStableFunc(found, func(a, b *served) int {
		if d := scores[b] - scores[a]; d != 0 {
			return d
		}
		if stale[a.skill] != stale[b.skill] {
			if stale[a.skill] {
				return -1
			}
			return 1
		}
		return strings.Compare(a.name, b.name)
	})
	var b strings.Builder
	fmt.Fprintf(&b, "%d of %d served skills matched", len(found), len(skills))
	if len(found) > maxFound {
		fmt.Fprintf(&b, "; these are the best %d", maxFound)
		found = found[:maxFound]
	}
	b.WriteString(". Load one that fits by giving its name as skill:")
	for _, sk := range found {
		b.WriteString(line(sk, stale, maxDescription))
	}
	b.WriteString("\n" + quoted)
	return text(b.String())
}
