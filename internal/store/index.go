package store

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

type segmentRef struct {
	path  string
	count int
}

// indexFile is one file of the index as a rebuild would have it.
type indexFile struct {
	path string
	data []byte
}

// buildIndex gives the files that a rebuild would write: each segment that is
// missing and then the root. It fails, naming the files, when a segment
// disagrees with its month or a month to be sealed holds a file that isn't an
// act.
func buildIndex(w *validate.Workspace) ([]indexFile, error) {
	x := w.Index
	var problems []string
	bad := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	for _, f := range w.Report.Findings {
		m, ok := strings.CutPrefix(f.File, "index/")
		// A segment that is listed and not there is put right in the root.
		if s := x.Segments[strings.TrimSuffix(m, ".yaml")]; ok && f.Level == validate.Breach && (s == nil || s.Written) {
			bad("%s: %s", f.File, f.Message)
		}
	}

	months := map[string]bool{}
	for m := range x.Segments {
		months[m] = true
	}
	for m := range x.Files {
		months[m] = true
	}
	var out []indexFile
	var segments []segmentRef
	var open []string
	for _, m := range slices.Sorted(maps.Keys(months)) {
		file, s, files := "index/"+m+".yaml", x.Segments[m], slices.Sorted(slices.Values(x.Files[m]))
		var ids, notActs []string
		for _, f := range files {
			id := strings.TrimSuffix(f, ".yaml")
			if _, ok := x.Acts[id]; ok {
				ids = append(ids, id)
			} else {
				notActs = append(notActs, "acts/"+m+"/"+f)
			}
		}
		switch {
		case s != nil && s.Written:
			unlisted, gone := s.Compare(files)
			if len(problems) == 0 && (len(unlisted) > 0 || len(gone) > 0) {
				bad("%s and its month disagree: files it doesn't list: %s; ids it lists that have no file: %s", file, list(unlisted), list(gone))
			}
			segments = append(segments, segmentRef{file, len(files)})
		case !x.Sealed(m):
			open = append(open, ids...)
		case s != nil && s.Count != len(files):
			bad("index.yaml counts %d files in %s, and it holds %d. %s is missing, so these are all of them: %s", s.Count, m, len(files), file, list(files))
		case len(notActs) > 0:
			bad("%s can't be written while the month holds a file that is not an act: %s", file, list(notActs))
		case len(files) > 0:
			out = append(out, indexFile{file, []byte("format: " + validate.Profile + "\n" + encodeEntries(x, ids))})
			segments = append(segments, segmentRef{file, len(files)})
		}
	}
	if len(problems) > 0 {
		return nil, errors.New("the index can't be rebuilt: " + strings.Join(problems, "\n"))
	}
	slices.Sort(open)
	return append(out, indexFile{"index.yaml", encodeRoot(segments, func() string { return encodeEntries(x, open) })}), nil
}

func list(s []string) string {
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, ", ")
}

func encodeRoot(segments []segmentRef, entries func() string) []byte {
	var b strings.Builder
	b.WriteString("format: " + validate.Profile + "\n")
	if len(segments) == 0 {
		b.WriteString("segments: []\n")
	} else {
		b.WriteString("segments:\n")
		for _, s := range segments {
			fmt.Fprintf(&b, "  - path: %s\n    count: %d\n", s.path, s.count)
		}
	}
	if entries == nil {
		b.WriteString("entries: []\n")
	} else {
		b.WriteString(entries())
	}
	return []byte(b.String())
}

func encodeEntries(x *validate.Index, ids []string) string {
	if len(ids) == 0 {
		return "entries: []\n"
	}
	var b strings.Builder
	b.WriteString("entries:\n")
	for _, id := range ids {
		e := x.Acts[id]
		fmt.Fprintf(&b, "  - id: %s\n    skill: %s\n    standing: %s\n    timestamp: %s\n", id, scalar(e.Skill), e.Standing, e.Timestamp)
	}
	return b.String()
}

// changed keeps the files that aren't already as a rebuild would have them. Line
// endings that git converted are no change.
func changed(root string, files []indexFile) ([]indexFile, error) {
	var out []indexFile
	for _, f := range files {
		have, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.path)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err != nil || !bytes.Equal(bytes.ReplaceAll(have, []byte("\r\n"), []byte("\n")), f.data) {
			out = append(out, f)
		}
	}
	return out, nil
}

func writeIndex(root string, files []indexFile) ([]string, error) {
	written := []string{}
	files, err := changed(root, files)
	if err != nil {
		return written, err
	}
	for _, f := range files {
		if err := writeFile(filepath.Join(root, filepath.FromSlash(f.path)), f.data); err != nil {
			return written, err
		}
		written = append(written, f.path)
	}
	return written, nil
}

// Rebuild brings the index up to date with the acts and gives the files that it
// wrote. With check it writes nothing, and gives the files it would write.
func Rebuild(root string, now time.Time, check bool) ([]string, error) {
	if !check {
		unlock, err := Lock(root)
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	w, err := validate.Open(root, now, nil)
	if err != nil {
		return nil, err
	}
	files, err := buildIndex(w)
	if err != nil {
		if check {
			return nil, apperr.CheckFailed("%w", err)
		}
		return nil, err
	}
	if !check {
		return writeIndex(root, files)
	}
	files, err = changed(root, files)
	out := []string{}
	for _, f := range files {
		out = append(out, f.path)
	}
	return out, err
}
