package store

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// staging begins the name of the directory a new version is put together in.
// It is beside skills/ and not in it, so a reader never takes it for a version.
const staging = ".technes-staging-"

// Source is who performs an act. A harness is always named except in the
// person's own act.
type Source struct{ Author, Harness, Model string }

// Written is what one write did.
type Written struct {
	Version  *validate.Version
	Act      *validate.Act
	Index    []string           // the index files that were written
	Warnings []validate.Finding // what the validator says of the new files
}

// An ActRequest is a change of standing to write.
type ActRequest struct {
	Skill    string // the skill path of the version
	Standing string
	Source   Source
	// Check can refuse, given the workspace as it is under the lock.
	Check func(*validate.Workspace, *validate.Version) error
}

// WriteAct writes one act about a version that is in place.
func WriteAct(root string, now func() time.Time, r ActRequest) (*Written, error) {
	unlock, err := Lock(root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	at := now()
	w, err := validate.Open(root, at, nil)
	if err != nil {
		return nil, err
	}
	v := w.Find(r.Skill)
	if v == nil {
		return nil, apperr.NotFound("%s is not in the workspace", r.Skill)
	}
	if err := Unchanged(v); err != nil {
		return nil, err
	}
	if err := r.Check(w, v); err != nil {
		return nil, err
	}
	return write(w, at, v.Skill, *v.Digest, "", r.Standing, r.Source)
}

// Unchanged refuses a version that can't be given a standing because its files
// aren't those that were written.
func Unchanged(v *validate.Version) error {
	if v.Digest == nil {
		return apperr.Refused("the files of %s can't be given a digest, so no act can be about them; run technes validate", v.Short())
	}
	if v.Changed() {
		return apperr.Refused("the files of %s have changed since every act about it, and a version's files never change; put them back, or draft them as a new version", v.Short())
	}
	return nil
}

// A DraftRequest is a skill to write as the next version.
type DraftRequest struct {
	Dir                             string // an ordinary skill directory
	RestsOn, DrawnFrom, AdaptedFrom []string
	Source                          Source
}

// Draft writes a skill as the next version of its name, with its drafted act.
func Draft(root string, now func() time.Time, r DraftRequest) (*Written, error) {
	files, name, err := readDraft(root, r.Dir)
	if err != nil {
		return nil, err
	}
	unlock, err := Lock(root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	at := now()
	w, err := validate.Open(root, at, nil)
	if err != nil {
		return nil, err
	}
	n, supersedes, err := next(w, name)
	if err != nil {
		return nil, err
	}
	files = append(files, validate.File{Path: Marker, Data: encodeReasons(r, supersedes), Mode: 0o644})

	if err := sweep(root); err != nil {
		return nil, err
	}
	stage, err := os.MkdirTemp(root, staging)
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	dir := filepath.Join(stage, "v", name)
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(p, f.Data, 0o644|f.Mode.Perm()&0o111); err != nil {
			return nil, err
		}
	}
	// What was written is what the act names, whatever was read.
	staged, problems, _, err := validate.Files(dir)
	if err != nil {
		return nil, err
	}
	if len(problems) > 0 {
		return nil, apperr.Refused("the skill can't be a version: %s", strings.Join(problems, "; "))
	}
	return write(w, at, fmt.Sprintf("%s/v%d/%s", name, n, name), validate.Digest(staged), dir, "drafted", r.Source)
}

// readDraft reads the skill to draft, and refuses one that can't be copied as it
// is.
func readDraft(root, dir string) ([]validate.File, string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, "", err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", apperr.NotFound("there is no directory %s", dir)
	} else if err != nil {
		return nil, "", err
	}
	has := func(name string) bool {
		return slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == name })
	}
	switch {
	case !has("SKILL.md"):
		return nil, "", apperr.Refused("%s has no SKILL.md, so it isn't a skill", dir)
	case has(Marker):
		return nil, "", apperr.Refused("%s has a %s, which draft writes itself from --rests-on and the other flags; take it out of the directory first", dir, Marker)
	case has(".git"):
		return nil, "", apperr.Refused("%s is a git repository, and its .git would become part of the version; draft from a copy without it", dir)
	case within(dir, root):
		return nil, "", apperr.Refused("%s holds the workspace itself", dir)
	}
	data, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return nil, "", err
	}
	front, err := validate.Frontmatter(data)
	if err != nil {
		return nil, "", apperr.Refused("%s: %v", filepath.Join(dir, "SKILL.md"), err)
	}
	metadata, _ := front["metadata"].(map[string]any)
	if declared, ok := metadata["technes"]; !ok {
		return nil, "", apperr.Refused("the SKILL.md in %s doesn't declare the profile. Add this to its frontmatter, under any metadata that is there:\n\nmetadata:\n  technes: %q\n", dir, validate.Profile)
	} else if declared != validate.Profile {
		return nil, "", apperr.Refused("the SKILL.md in %s declares %v, and this tool writes %q", dir, declared, validate.Profile)
	}
	name, _ := front["name"].(string)
	if !validate.ValidName(name) {
		return nil, "", apperr.Refused("the SKILL.md in %s has no name that a skill can have: %q", dir, name)
	}
	files, problems, _, err := validate.Files(dir)
	if err != nil {
		return nil, "", err
	}
	if len(problems) > 0 {
		return nil, "", apperr.Refused("%s can't be copied as a version: %s", dir, strings.Join(problems, "; "))
	}
	return files, name, nil
}

// within says whether path is dir or lies in it.
func within(dir, path string) bool {
	if d, err := filepath.EvalSymlinks(dir); err == nil {
		dir = d
	}
	if p, err := filepath.EvalSymlinks(path); err == nil {
		path = p
	}
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

// next gives the number of the next version of a skill, and the reference to
// the one before it when there is one.
func next(w *validate.Workspace, name string) (int, string, error) {
	highest := 0
	entries, err := os.ReadDir(filepath.Join(w.Root, "skills", name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return 0, "", err
	}
	for _, e := range entries {
		var n int
		if _, err := fmt.Sscanf(e.Name(), "v%d", &n); err == nil && e.Name() == fmt.Sprintf("v%d", n) {
			highest = max(highest, n)
		}
	}
	if highest == 0 {
		return 1, "", nil
	}
	v := w.Find(fmt.Sprintf("%s/v%d", name, highest))
	if v == nil {
		return 0, "", apperr.Refused("skills/%s/v%d is there and isn't a version, so the next can't supersede it; run technes validate", name, highest)
	}
	if err := Unchanged(v); err != nil {
		return 0, "", err
	}
	return highest + 1, v.Skill + "@" + *v.Digest, nil
}

func encodeReasons(r DraftRequest, supersedes string) []byte {
	var b strings.Builder
	field := func(key string, values []string, always bool) {
		switch {
		case len(values) == 0 && always:
			b.WriteString(key + ": []\n")
		case len(values) == 1 && !always:
			b.WriteString(key + ": " + scalar(values[0]) + "\n")
		case len(values) > 0:
			b.WriteString(key + ":\n")
			for _, v := range values {
				b.WriteString("  - " + scalar(v) + "\n")
			}
		}
	}
	field("rests_on", r.RestsOn, true)
	field("drawn_from", r.DrawnFrom, true)
	if supersedes != "" {
		field("supersedes", []string{supersedes}, false)
	}
	field("adapted_from", r.AdaptedFrom, false)
	return []byte(b.String())
}

// sweep removes what a draft that was killed left behind. The caller holds the
// lock, so no other draft is using it.
func sweep(root string) error {
	left, err := filepath.Glob(filepath.Join(root, staging+"*"))
	for _, p := range left {
		err = errors.Join(err, os.RemoveAll(p))
	}
	return err
}

// write checks an act, and the version in stage when there is one, and only then
// puts them in place. The caller holds the lock.
func write(w *validate.Workspace, at time.Time, skill, digest, stage, standing string, by Source) (*Written, error) {
	id, minted := mint(w.Index, at)
	month := minted.Format("2006-01")
	if file := sealedBy(w.Index, month); file != "" {
		return nil, apperr.Refused("nothing was written: %s is sealed if the clock that made %s was right. Check this computer's clock, and if it is right remove that file", month, file)
	}
	file := "acts/" + month + "/" + id + ".yaml"
	data := encodeAct(id, skill+"@"+digest, standing, by, at)

	after, err := validate.Open(w.Root, at, &validate.Proposed{Skill: skill, Dir: stage, File: file, Act: data})
	if err != nil {
		return nil, err
	}
	out := &Written{Version: after.Find(skill)}
	var breaches []string
	for _, f := range after.Report.Findings {
		switch {
		case f.File != file && (stage == "" || !strings.HasPrefix(f.File+"/", "skills/"+skill+"/")):
		case f.Level == validate.Breach:
			breaches = append(breaches, fmt.Sprintf("%s: %s [%s]", strings.TrimPrefix(f.File, "skills/"+skill+"/"), f.Message, f.Section))
		default:
			out.Warnings = append(out.Warnings, f)
		}
	}
	if len(breaches) > 0 {
		return nil, apperr.Refused("nothing was written, because it would not be valid:\n%s", strings.Join(breaches, "\n"))
	}
	if out.Version == nil {
		return nil, apperr.Refused("nothing was written, because %s would not be a version", skill)
	}
	for _, a := range out.Version.Acts {
		if a.ID == id {
			out.Act = a
		}
	}
	switch {
	case out.Act == nil:
		return nil, apperr.Refused("nothing was written, because the act would not be about %s", skill)
	case out.Act.Ignored != "":
		return nil, apperr.Refused("nothing was written, because the act would have no effect: %s", out.Act.Ignored)
	case out.Version.Latest != out.Act:
		return nil, apperr.Refused("nothing was written, because the act would have no effect: %s has a later one, %s at %s; check this computer's clock", out.Version.Short(), out.Version.Latest.ID, out.Version.Latest.Timestamp)
	}
	index, err := buildIndex(after)
	if err != nil {
		return nil, apperr.Refused("nothing was written, because %w", err)
	}

	if stage != "" {
		// v<n> moves with what it holds, so it is never there and empty.
		final := filepath.Dir(filepath.Join(w.Root, "skills", filepath.FromSlash(skill)))
		if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
			return nil, err
		}
		if err := os.Rename(filepath.Dir(stage), final); err != nil {
			return nil, err
		}
		stage = final
	}
	if err := writeFile(filepath.Join(w.Root, filepath.FromSlash(file)), data); err != nil {
		if stage != "" {
			err = errors.Join(err, os.RemoveAll(stage))
		}
		return nil, err
	}
	if out.Index, err = writeIndex(w.Root, index); err != nil {
		return nil, fmt.Errorf("%s is written, and the index is not up to date; run technes index: %w", file, err)
	}
	return out, nil
}

// sealedBy gives a file that seals a month, or nothing. By a clock that is slow
// such a file is not an act, so it is the file names that tell.
func sealedBy(x *validate.Index, month string) string {
	for _, m := range slices.Sorted(maps.Keys(x.Files)) {
		for _, f := range x.Files[m] {
			t, ok := validate.MintedAt(strings.TrimSuffix(f, ".yaml"))
			if ok && t.Format("2006-01") == m && validate.Seals(m, month) {
				return "acts/" + m + "/" + f
			}
		}
	}
	return ""
}

// mint gives an act's id. It comes after every id of the same moment in the
// workspace, so that acts with equal timestamps keep the order they were
// written in, whichever process wrote them (RFC 9562, section 6.2, method 1).
func mint(x *validate.Index, at time.Time) (string, time.Time) {
	u := uuid.New() // version 4, for its random bits
	ms, count := at.UnixMilli(), int64(u[6]&0x07)<<8|int64(u[7])
	last := int64(-1) // the instant and the counter, as one number
	for id := range x.Acts {
		t, ok := validate.MintedAt(id)
		if !ok || t.UnixMilli() < ms || t.UnixMilli()-ms > 1000 {
			continue
		}
		have, err := uuid.Parse(strings.TrimPrefix(id, "act_"))
		if err == nil {
			last = max(last, t.UnixMilli()<<12|int64(have[6]&0x0f)<<8|int64(have[7]))
		}
	}
	if last >= 0 {
		last++
		ms, count = last>>12, last&0x0fff
	}
	for i := range 6 {
		u[i] = byte(ms >> (40 - 8*i))
	}
	u[6], u[7] = 0x70|byte(count>>8), byte(count)
	return "act_" + u.String(), time.UnixMilli(ms).UTC()
}

func encodeAct(id, skill, standing string, by Source, at time.Time) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "id: %s\ntype: act\nskill: %s\nstanding: %s\nsource:\n", id, scalar(skill), standing)
	for _, f := range [][2]string{{"author", by.Author}, {"harness", by.Harness}, {"model", by.Model}} {
		if f[1] != "" {
			fmt.Fprintf(&b, "  %s: %s\n", f[0], scalar(f[1]))
		}
	}
	fmt.Fprintf(&b, "timestamp: %s\n", at.UTC().Format("2006-01-02T15:04:05Z"))
	return []byte(b.String())
}
