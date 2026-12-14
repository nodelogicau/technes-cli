package validate

import (
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var (
	segmentPath = regexp.MustCompile(`^index/([0-9]{4}-(?:0[1-9]|1[0-2]))\.yaml$`)
	entryFields = []string{"id", "skill", "standing", "timestamp"}
)

// An Entry is an act as the index mirrors it.
type Entry struct{ Skill, Standing, Timestamp string }

// A Segment is what is known of one month in the index. Its entries are nil
// when there is no file, or none that can be read.
type Segment struct {
	Listed, Written bool
	Count           int
	Entries         map[string]Entry
}

// Index is what a rebuild of the index needs to know.
type Index struct {
	Acts     map[string]Entry    // every act, by id
	Files    map[string][]string // the files of each month, acts or not
	Segments map[string]*Segment // by month
	newest   int
}

// Sealed says whether a month, such as 2026-12, is sealed.
func (x *Index) Sealed(m string) bool {
	t, err := time.Parse("2006-01", m)
	return err == nil && x.newest-month(t) >= 2
}

// Seals says whether an act minted in one month seals another.
func Seals(by, m string) bool {
	t, err := time.Parse("2006-01", by)
	return err == nil && (&Index{newest: month(t)}).Sealed(m)
}

// index compares the index with the acts. What disagrees with a sealed month is
// a breach, and what a rebuild would put right is a warning.
func (c *checker) index(acts []*Act, files map[string][]string) error {
	byID := map[string]Entry{}
	newest := 0
	for _, a := range acts {
		if t, ok := minted(a.ID); ok && len(a.problems) == 0 { // only an act seals a month
			byID[a.ID] = Entry{a.Skill, a.Standing, a.Timestamp}
			newest = max(newest, month(t))
		}
	}
	segments := map[string]*Segment{}
	c.known = &Index{Acts: byID, Files: files, Segments: segments, newest: newest}
	sealed := c.known.Sealed
	root, written, err := c.indexRoot(segments)
	if err != nil {
		return err
	}
	if !written && len(acts) > 0 {
		c.warn("index.yaml", secIndex, "there is no index; a rebuild would write it")
	}
	if err := c.segments(segments); err != nil {
		return err
	}

	for _, m := range slices.Sorted(maps.Keys(segments)) {
		c.segment(m, segments[m], files[m], byID, sealed(m), root != nil)
	}
	for _, m := range slices.Sorted(maps.Keys(files)) {
		if sealed(m) && segments[m] == nil && root != nil {
			c.warn("index.yaml", secSharding, "is out of date: %s is sealed and has acts, and there is no segment for it", m)
		}
	}
	if root == nil {
		return nil
	}
	var open []string
	for m, names := range files {
		if sealed(m) {
			continue
		}
		for _, n := range names {
			id := strings.TrimSuffix(n, ".yaml")
			if _, ok := byID[id]; ok {
				open = append(open, id)
			}
		}
	}
	slices.Sort(open)
	for _, id := range open {
		if e, ok := root[id]; !ok {
			c.warn("index.yaml", secIndex, "is out of date: it has no entry for %s", id)
		} else if byID[id] != e {
			c.warn("index.yaml", secIndex, "its entry for %s is not what the act says", id)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(root)) {
		if !slices.Contains(open, id) {
			c.warn("index.yaml", secIndex, "is out of date: it has an entry for %s, which is not an act in an open month", id)
		}
	}
	return nil
}

// Compare gives the files of the month that the segment doesn't list, and the
// ids it lists that have no file.
func (s *Segment) Compare(files []string) (unlisted, gone []string) {
	ids := map[string]bool{}
	for _, f := range files {
		id := strings.TrimSuffix(f, ".yaml")
		ids[id] = true
		if _, ok := s.Entries[id]; !ok {
			unlisted = append(unlisted, f)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.Entries)) {
		if !ids[id] {
			gone = append(gone, id)
		}
	}
	return unlisted, gone
}

// segment compares one month's segment with the month's directory.
func (c *checker) segment(m string, s *Segment, files []string, acts map[string]Entry, sealed, rootWritten bool) {
	file := "index/" + m + ".yaml"
	unlisted, gone := s.Compare(files)
	ids := map[string]bool{}
	for _, f := range files {
		ids[strings.TrimSuffix(f, ".yaml")] = true
	}
	for i, f := range unlisted {
		unlisted[i] = "acts/" + m + "/" + f
	}
	names := ""
	if len(unlisted) > 0 {
		names += "; files the segment does not list: " + strings.Join(unlisted, ", ")
	}
	if len(gone) > 0 {
		names += "; ids it lists that have no file: " + strings.Join(gone, ", ")
	}
	switch {
	case s.Listed && s.Count != len(files):
		c.breach("index.yaml", secSharding, "%s holds %d files, and its count is %d%s", m, len(files), s.Count, names)
	case s.Entries != nil && names != "":
		c.breach(file, secSharding, "the segment and its month disagree%s", names)
	}
	for _, id := range slices.Sorted(maps.Keys(s.Entries)) {
		if a, ok := acts[id]; ok && ids[id] && a != s.Entries[id] {
			c.breach(file, secIndex, "its entry for %s is not what the act says, and neither may change", id)
		}
	}
	if !s.Written {
		c.warn("index.yaml", secIndex, "lists %s, which is not there; a rebuild would write it", file)
	}
	if !s.Listed && rootWritten {
		c.warn("index.yaml", secIndex, "is out of date: it does not list %s", file)
	}
	if !sealed {
		c.breach(file, secIndex, "is a segment for a month that is not sealed; remove it and rebuild")
	}
}

// indexRoot reads index.yaml: its entries, which are nil when it can't be read,
// and the segments it lists. It also says whether there is such a file.
func (c *checker) indexRoot(segments map[string]*Segment) (map[string]Entry, bool, error) {
	const file = "index.yaml"
	written, err := exists(c.root, file)
	if err != nil || !written {
		return nil, false, err
	}
	m, ok, err := c.indexFile(file)
	if err != nil || !ok {
		return nil, true, err
	}
	var paths []string
	if !m.has("segments") {
		c.breach(file, secIndex, "segments is missing; write [] when there are none")
	} else {
		if !isList(m.values["segments"]) {
			c.breach(file, secIndex, "segments must be a list")
		} else {
			for _, n := range deref(m.values["segments"]).Content {
				sm, _ := asMapping(n)
				p, _ := text(sm.values["path"])
				match := segmentPath.FindStringSubmatch(p)
				count := deref(sm.values["count"])
				if match == nil || typeOf(count) != "integer" || len(sm.keys) != 2 {
					c.breach(file, secIndex, "a segment must have a path, index/<month>.yaml, and a count, on line %d", n.Line)
					continue
				}
				number, err := strconv.Atoi(count.Value)
				if err != nil {
					number = -1 // no directory has this many files
				}
				paths = append(paths, p)
				segments[match[1]] = &Segment{Listed: true, Count: number}
			}
		}
	}
	if !sortedStrictly(paths) {
		c.breach(file, secIndex, "segments must be sorted by path, with none twice")
	}
	return c.indexEntries(file, m), true, nil
}

// segments reads the files under index/.
func (c *checker) segments(segments map[string]*Segment) error {
	found, err := c.list("index")
	if err != nil {
		return err
	}
	for _, e := range found {
		if hidden(e.Name()) {
			continue
		}
		file := path.Join("index", e.Name())
		match := segmentPath.FindStringSubmatch(file)
		if match == nil || !e.Type().IsRegular() {
			c.warn(file, secIndex, "is not a segment, index/<month>.yaml")
			continue
		}
		m, ok, err := c.indexFile(file)
		if err != nil {
			return err
		}
		s := segments[match[1]]
		if s == nil {
			s = &Segment{}
			segments[match[1]] = s
		}
		// With no entries read, only the count is compared.
		s.Written = true
		if ok {
			s.Entries = c.indexEntries(file, m)
		}
	}
	return nil
}

// indexFile reads a file of the index, with false when it is not a mapping.
func (c *checker) indexFile(file string) (mapping, bool, error) {
	data, err := os.ReadFile(c.abs(file))
	if err != nil {
		return mapping{}, false, err
	}
	m, err := parseMapping(data)
	if err != nil {
		c.breach(file, secIndex, "%v", err)
		return mapping{}, false, nil
	}
	if f, _ := text(m.values["format"]); f != Profile {
		c.breach(file, secIndex, "format must be %s, as the workspace's is", Profile)
	}
	return m, true, nil
}

// indexEntries reads the entries of an index file; it gives nil when they can't
// be read, which is not the same as there being none.
func (c *checker) indexEntries(file string, m mapping) map[string]Entry {
	if !m.has("entries") {
		c.breach(file, secIndex, "entries is missing; write [] when there are none")
		return nil
	}
	if !isList(m.values["entries"]) {
		c.breach(file, secIndex, "entries must be a list")
		return nil
	}
	out := map[string]Entry{}
	var ids []string
	for _, n := range deref(m.values["entries"]).Content {
		if id, e, ok := readEntry(n); ok {
			ids = append(ids, id)
			out[id] = e
		} else {
			c.breach(file, secIndex, "an entry must have exactly id, skill, standing and timestamp, on line %d", n.Line)
		}
	}
	if !sortedStrictly(ids) {
		c.breach(file, secIndex, "entries must be sorted by id, with none twice")
	}
	return out
}

func readEntry(n *yaml.Node) (string, Entry, bool) {
	m, err := asMapping(n)
	if err != nil || len(m.keys) != len(entryFields) {
		return "", Entry{}, false
	}
	var values []string
	for _, k := range entryFields {
		v, problem := text(m.values[k])
		if problem != "" {
			return "", Entry{}, false
		}
		values = append(values, v)
	}
	return values[0], Entry{values[1], values[2], values[3]}, true
}
