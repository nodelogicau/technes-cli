package practice

import (
	"slices"
	"strings"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// Written is the result of a verb or a tool that wrote an act.
type Written struct {
	Act      WrittenAct         `json:"act"`
	Skill    string             `json:"skill"`
	Digest   string             `json:"digest"`
	Standing string             `json:"standing"`
	Index    []string           `json:"index"`
	Warnings []validate.Finding `json:"warnings"`
}

// WrittenAct is the act that was written.
type WrittenAct struct {
	ID   string `json:"id"`
	File string `json:"file"`
}

// WrittenOf reports what a write did.
func WrittenOf(w *store.Written) Written {
	out := Written{
		Act: WrittenAct{w.Act.ID, w.Act.File}, Skill: w.Version.Skill, Digest: *w.Version.Digest,
		Standing: *w.Version.Standing, Index: w.Index, Warnings: w.Warnings,
	}
	if out.Warnings == nil {
		out.Warnings = []validate.Finding{}
	}
	return out
}

// References refuses what must not be written as a reference, and drops repeats.
// from is the flag or the argument that they were given with.
func References(from string, refs *[]string) error {
	var out []string
	for i, r := range *refs {
		r = strings.TrimSpace(r)
		if r == "" {
			return apperr.Usage("%s is empty", from)
		}
		if validate.GrantsAccess(r) {
			// The message doesn't repeat it: what is printed is often kept.
			return apperr.Refused("%s number %d looks as if it gives access to what it names, such as a URL with a token in it. A version's files never change, so it couldn't be taken out again. Name the record without opening it", from, i+1)
		}
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	*refs = out
	return nil
}

// MayAct refuses what a harness must not do, though some of it would be valid
// (the README's "Whose act it is"). option is the flag or the argument that says
// that the person asked.
func MayAct(w *validate.Workspace, v *validate.Version, by store.Source, onRequest bool, option string) error {
	if d := v.Decision; d != nil {
		return apperr.Refused("%s has decided about %s, in %s (%s, %s), and only they change that. They can run technes decide %s", w.Person, v.Short(), d.ID, d.Standing, d.Timestamp, v.Short())
	}
	first := First(v)
	switch {
	case onRequest:
		return nil
	case first == nil:
		return apperr.Refused("no act says who wrote %s, so it can't be taken to be this harness's own. If the person asked for this, add %s", v.Short(), option)
	case first.Harness != by.Harness || first.Author != by.Author:
		return apperr.Refused("%s was written by %s, and this act would be by %s. If the person asked for it, add %s", v.Short(), source(first.Author, first.Harness), source(by.Author, by.Harness), option)
	}
	return nil
}

func source(author, harness string) string {
	if author == "" {
		author = "no author"
	}
	if harness == "" {
		harness = "no harness"
	}
	return author + " with " + harness
}
