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

// entry is an act as the index mirrors it.
type entry struct{ skill, standing, timestamp string }

// segment is what is known of one month in the index.
type segment struct {
	listed, written bool
	count           int
	entries         map[string]entry
}

// index compares the index with the acts. What disagrees with a sealed month is
// a breach, and what a rebuild would put right is a warning.
func (c *checker) index(acts []*act, files map[string][]string) error {
	byID := map[string]entry{}
	newest := 0
	for _, a := range acts {
		if t, ok := minted(a.id); ok && len(a.problems) == 0 { // only an act seals a month
			byID[a.id] = entry{a.skill, a.standing, a.timestamp}
			newest = max(newest, month(t))
		}
	}
	sealed := func(m string) bool {
		t, err := time.Parse("2006-01", m)
		return err == nil && newest-month(t) >= 2
	}

	segments := map[string]*segment{}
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

// segment compares one month's segment with the month's directory.
func (c *checker) segment(m string, s *segment, files []string, acts map[string]entry, sealed, rootWritten bool) {
	file := "index/" + m + ".yaml"
	var unlisted, gone []string
	ids := map[string]bool{}
	for _, f := range files {
		id := strings.TrimSuffix(f, ".yaml")
		ids[id] = true
		if _, ok := s.entries[id]; !ok {
			unlisted = append(unlisted, "acts/"+m+"/"+f)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.entries)) {
		if !ids[id] {
			gone = append(gone, id)
		}
	}
	names := ""
	if len(unlisted) > 0 {
		names += "; files the segment does not list: " + strings.Join(unlisted, ", ")
	}
	if len(gone) > 0 {
		names += "; ids it lists that have no file: " + strings.Join(gone, ", ")
	}
	switch {
	case s.listed && s.count != len(files):
		c.breach("index.yaml", secSharding, "%s holds %d files, and its count is %d%s", m, len(files), s.count, names)
	case s.entries != nil && names != "":
		c.breach(file, secSharding, "the segment and its month disagree%s", names)
	}
	for _, id := range slices.Sorted(maps.Keys(s.entries)) {
		if a, ok := acts[id]; ok && ids[id] && a != s.entries[id] {
			c.breach(file, secIndex, "its entry for %s is not what the act says, and neither may change", id)
		}
	}
	if !s.written {
		c.warn("index.yaml", secIndex, "lists %s, which is not there; a rebuild would write it", file)
	}
	if !s.listed && rootWritten {
		c.warn("index.yaml", secIndex, "is out of date: it does not list %s", file)
	}
	if !sealed {
		c.breach(file, secIndex, "is a segment for a month that is not sealed; remove it and rebuild")
	}
}

// indexRoot reads index.yaml: its entries, which are nil when it can't be read,
// and the segments it lists. It also says whether there is such a file.
func (c *checker) indexRoot(segments map[string]*segment) (map[string]entry, bool, error) {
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
				segments[match[1]] = &segment{listed: true, count: number}
			}
		}
	}
	if !sortedStrictly(paths) {
		c.breach(file, secIndex, "segments must be sorted by path, with none twice")
	}
	return c.indexEntries(file, m), true, nil
}

// segments reads the files under index/.
func (c *checker) segments(segments map[string]*segment) error {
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
			s = &segment{}
			segments[match[1]] = s
		}
		// With no entries read, only the count is compared.
		s.written = true
		if ok {
			s.entries = c.indexEntries(file, m)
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
func (c *checker) indexEntries(file string, m mapping) map[string]entry {
	if !m.has("entries") {
		c.breach(file, secIndex, "entries is missing; write [] when there are none")
		return nil
	}
	if !isList(m.values["entries"]) {
		c.breach(file, secIndex, "entries must be a list")
		return nil
	}
	out := map[string]entry{}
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

func readEntry(n *yaml.Node) (string, entry, bool) {
	m, err := asMapping(n)
	if err != nil || len(m.keys) != len(entryFields) {
		return "", entry{}, false
	}
	var values []string
	for _, k := range entryFields {
		v, problem := text(m.values[k])
		if problem != "" {
			return "", entry{}, false
		}
		values = append(values, v)
	}
	return values[0], entry{values[1], values[2], values[3]}, true
}
