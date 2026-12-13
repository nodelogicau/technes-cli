package validate

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var versionRef = regexp.MustCompile(`^([^/\n]+)/v([1-9][0-9]*)/([^/\n]+)@(sha256:[0-9a-f]{64})$`)

// ref is a version reference: a skill path and a version digest.
type ref struct {
	name, number string
	digest       string
}

func (r ref) skillPath() string { return r.name + "/v" + r.number + "/" + r.name }

func parseRef(s string) (ref, bool) {
	m := versionRef.FindStringSubmatch(s)
	if m == nil || m[1] != m[3] {
		return ref{}, false
	}
	return ref{name: m[1], number: m[2], digest: m[4]}, true
}

// desktopFiles are written by a desktop that shows a directory. They are not
// part of a version.
var desktopFiles = []string{".DS_Store", "Thumbs.db", "desktop.ini"}

// digest computes a version digest. The problems are what the directory holds
// that a version must not; when there are any, it has no digest. The files left
// out are those a desktop added.
func digest(dir string) (value string, problems, leftOut []string, err error) {
	type line struct{ path, text string }
	var lines []line
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			problems = append(problems, fmt.Sprintf("%q is a symbolic link", rel))
		case !d.Type().IsRegular():
			problems = append(problems, fmt.Sprintf("%q is not a regular file", rel))
		case strings.Contains(rel, "\n"):
			problems = append(problems, fmt.Sprintf("the path %q contains a line feed", rel))
		case !utf8.ValidString(rel):
			problems = append(problems, fmt.Sprintf("the path %q is not UTF-8", rel))
		case slices.Contains(desktopFiles, d.Name()):
			leftOut = append(leftOut, rel)
		default:
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			lines = append(lines, line{rel, fmt.Sprintf("sha256:%x %s\n", sha256.Sum256(data), rel)})
		}
		return nil
	})
	if err != nil || len(problems) > 0 {
		return "", problems, leftOut, err
	}
	// Byte order of UTF-8 is code point order.
	slices.SortFunc(lines, func(a, b line) int { return strings.Compare(a.path, b.path) })
	h := sha256.New()
	for _, l := range lines {
		h.Write([]byte(l.text))
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil)), nil, leftOut, nil
}
