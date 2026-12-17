package store

// Pointers, as particulars, intentions and episodes have them: a .technes file
// whose first line that isn't blank or a comment is the path of a workspace.
//
// Origin: nodelogicau/episodes-cli internal/store/workspace.go @ f92396e
// (readPointer, followPointer and WritePointer). technes adds that a pointer
// can't be written inside a workspace, where it would change a version's
// digest, and refuses with its own exit codes.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/nodelogicau/technes-cli/internal/apperr"
)

// PointerFile names a workspace from a directory that isn't one.
const PointerFile = ".technes"

// How a workspace was found.
const (
	ByFlag    = "flag"
	ByEnv     = "env"
	ByMarker  = "marker"
	ByPointer = "pointer"
)

// Found is a workspace and how it was found.
type Found struct {
	Root    string `json:"root"`
	By      string `json:"found_by"`
	Pointer string `json:"pointer,omitempty"`
}

// Find gives the root of the workspace that Locate finds.
func Find(flag, env, dir string) (string, error) {
	f, err := Locate(flag, env, dir)
	if err != nil {
		return "", err
	}
	return f.Root, nil
}

// Locate finds the workspace: the one named by the flag, then by the
// environment, then the nearest at or above the directory. In each directory
// a workspace's technes.yaml comes before a pointer. What the flag, the
// environment or a pointer names must be a workspace, or a directory holding a
// pointer to one: there is no falling back to the search, and no second hop.
func Locate(flag, env, dir string) (*Found, error) {
	for _, named := range []struct{ by, name, dir string }{{ByFlag, "--workspace", flag}, {ByEnv, EnvWorkspace, env}} {
		if named.dir == "" {
			continue
		}
		root, err := filepath.Abs(named.dir)
		if err != nil {
			return nil, err
		}
		if ok, err := isWorkspace(root); err != nil {
			return nil, err
		} else if ok {
			return &Found{Root: root, By: named.by}, nil
		}
		pointer := filepath.Join(root, PointerFile)
		if target, ok, err := readPointer(pointer); err != nil {
			return nil, err
		} else if ok {
			return follow(pointer, target)
		}
		return nil, apperr.NoWorkspace("%s names %s, which is not a workspace: it has no %s with a workspace key, and no %s", named.name, named.dir, Marker, PointerFile)
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for {
		if ok, err := isWorkspace(dir); err != nil {
			return nil, err
		} else if ok {
			return &Found{Root: dir, By: ByMarker}, nil
		}
		pointer := filepath.Join(dir, PointerFile)
		if target, ok, err := readPointer(pointer); err != nil {
			return nil, err
		} else if ok {
			return follow(pointer, target)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, apperr.NoWorkspace("no workspace found: run technes init, or set --workspace or %s, or write a %s with technes workspace pointer", EnvWorkspace, PointerFile)
		}
		dir = parent
	}
}

func follow(pointer, target string) (*Found, error) {
	if ok, err := isWorkspace(target); err != nil {
		return nil, err
	} else if !ok {
		return nil, apperr.NoWorkspace("%s names %s, which is not a workspace: it has no %s with a workspace key", pointer, target, Marker)
	}
	return &Found{Root: target, By: ByPointer, Pointer: pointer}, nil
}

// readPointer reads a pointer's path, relative to the pointer's directory or
// absolute. ok is false when there is no pointer.
func readPointer(path string) (target string, ok bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	} else if err != nil {
		return "", false, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = filepath.FromSlash(line)
		if !filepath.IsAbs(line) {
			line = filepath.Join(filepath.Dir(path), line)
		}
		return filepath.Clean(line), true, nil
	}
	return "", false, apperr.NoWorkspace("%s is empty: it names no workspace", path)
}

// Pointer is a pointer written, or one that would be.
type Pointer struct {
	Pointer  string `json:"pointer"`
	Root     string `json:"root"`
	Target   string `json:"target"`
	Relative bool   `json:"relative"`
	// Unchanged is true when the pointer already named the workspace.
	Unchanged bool `json:"-"`
}

// PlanPointer checks that a pointer to root can be written in the directory
// at, without writing it or needing root to be a workspace yet.
func PlanPointer(at, root string, force bool) (*Pointer, error) {
	at, err := filepath.Abs(at)
	if err != nil {
		return nil, err
	}
	if root, err = filepath.Abs(root); err != nil {
		return nil, err
	}
	if info, err := os.Stat(at); err != nil || !info.IsDir() {
		return nil, apperr.Usage("%s isn't a directory to write a pointer in", at)
	}
	if _, err := os.Stat(filepath.Join(at, Marker)); err == nil {
		return nil, apperr.Refused("%s has a %s, which comes before a pointer beside it: a pointer there would never be read", at, Marker)
	}
	for dir := at; ; {
		if ok, err := isWorkspace(dir); err != nil {
			return nil, err
		} else if ok {
			return nil, apperr.Refused("%s is inside the workspace at %s: a pointer there could change a skill version's digest", at, dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	p := &Pointer{Pointer: filepath.Join(at, PointerFile), Root: root, Target: root}
	if rel, err := filepath.Rel(at, root); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		p.Target, p.Relative = filepath.ToSlash(rel), true
	}
	existing, ok, err := readPointer(p.Pointer)
	switch {
	case err != nil && !force:
		return nil, err
	case ok && existing == root:
		p.Unchanged = true
	case ok && !force:
		return nil, apperr.Refused("%s already names %s; pass --force to replace it", p.Pointer, existing)
	}
	return p, nil
}

// Write writes the pointer, unless it already named the workspace.
func (p *Pointer) Write() error {
	if p.Unchanged {
		return nil
	}
	return writeFile(p.Pointer, []byte(p.Target+"\n"))
}

// WritePointer writes a pointer in at to the workspace at root.
func WritePointer(at, root string, force bool) (*Pointer, error) {
	if ok, err := isWorkspace(root); err != nil {
		return nil, err
	} else if !ok {
		return nil, apperr.NoWorkspace("%s is not a workspace: it has no %s with a workspace key", root, Marker)
	}
	p, err := PlanPointer(at, root, force)
	if err != nil {
		return nil, err
	}
	return p, p.Write()
}

// Person gives the person a workspace records.
func Person(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, Marker))
	if err != nil {
		return "", err
	}
	var m struct {
		Person string `yaml:"person"`
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return "", err
	}
	return m.Person, nil
}
