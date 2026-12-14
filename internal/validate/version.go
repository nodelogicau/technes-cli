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

// A File is one file of a version, with its path from the version's directory.
type File struct {
	Path string
	Data []byte
	Mode fs.FileMode
}

// Files reads the files that make up the version in a directory, in the order
// its digest takes them. The problems are what the directory holds that a
// version must not, and leftOut the files a desktop added.
func Files(dir string) (files []File, problems, leftOut []string, err error) {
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
			info, err := d.Info()
			if err != nil {
				return err
			}
			files = append(files, File{rel, data, info.Mode()})
		}
		return nil
	})
	// Byte order of UTF-8 is code point order.
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files, problems, leftOut, err
}

// Digest is the version digest of the files that Files gives.
func Digest(files []File) string {
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s %s\n", f.Digest(), f.Path)
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil))
}

// Digest is the digest of the file's bytes.
func (f File) Digest() string { return fmt.Sprintf("sha256:%x", sha256.Sum256(f.Data)) }

// digest computes a version digest. When there are problems, it has none.
func digest(dir string) (value string, problems, leftOut []string, err error) {
	files, problems, leftOut, err := Files(dir)
	if err != nil || len(problems) > 0 {
		return "", problems, leftOut, err
	}
	return Digest(files), nil, leftOut, nil
}
