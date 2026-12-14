// Package store finds a workspace and writes to it: versions, acts and the
// index. It reads through internal/validate, and runs no git command.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// Marker is the file that marks a workspace. A skill has one of the same name,
// without a workspace key.
const Marker = "technes.yaml"

// EnvWorkspace names the workspace when --workspace doesn't.
const EnvWorkspace = "TECHNES_WORKSPACE"

// Find gives the root of the workspace: the one named by the flag, then by the
// environment, then the nearest at or above the directory.
func Find(flag, env, dir string) (string, error) {
	for _, named := range []struct{ by, dir string }{{"--workspace", flag}, {EnvWorkspace, env}} {
		if named.dir == "" {
			continue
		}
		root, err := filepath.Abs(named.dir)
		if err != nil {
			return "", err
		}
		if ok, err := isWorkspace(root); err != nil {
			return "", err
		} else if !ok {
			return "", apperr.NoWorkspace("%s names %s, which is not a workspace: it has no %s with a workspace key", named.by, named.dir, Marker)
		}
		return root, nil
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if ok, err := isWorkspace(dir); err != nil || ok {
			return dir, err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", apperr.NoWorkspace("no workspace found: run technes init, or set --workspace or %s", EnvWorkspace)
		}
		dir = parent
	}
}

// isWorkspace says whether a directory's technes.yaml marks a workspace. One
// that can't be read is an error, except beside a SKILL.md, where it is a
// skill's.
func isWorkspace(dir string) (bool, error) {
	file := filepath.Join(dir, Marker)
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	var m map[string]yaml.Node
	if err := yaml.Unmarshal(data, &m); err != nil {
		if _, statErr := os.Stat(filepath.Join(dir, "SKILL.md")); statErr == nil {
			return false, nil
		}
		return false, errors.New(file + " can't be read: " + err.Error())
	}
	_, ok := m["workspace"]
	return ok, nil
}

// CheckFormat refuses a workspace that follows another version of the profile.
func CheckFormat(root string) error {
	data, err := os.ReadFile(filepath.Join(root, Marker))
	if err != nil {
		return err
	}
	var m struct {
		Format yaml.Node `yaml:"format"`
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return err
	}
	if m.Format.Value != validate.Profile {
		return errors.New("the workspace at " + root + " follows \"" + m.Format.Value + "\", and this tool implements only " + validate.Profile)
	}
	return nil
}

// Lock takes the workspace's write lock, which is on technes.yaml itself, and
// gives the function that releases it. A process that ends releases it too.
//
// Origin: nodelogicau/episodes-cli internal/store/lock.go @ 93ae1917f4db
func Lock(root string) (unlock func(), err error) {
	f, err := os.OpenFile(filepath.Join(root, Marker), os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	if err := lockFile(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() {
		_ = unlockFile(f)
		_ = f.Close()
	}, nil
}

// writeFile puts a file in place whole, or not at all. Its temporary name
// begins with a dot, so a reader passes over one that was left behind.
func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".technes-tmp-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(data)
	err = errors.Join(err, f.Chmod(0o644), f.Sync(), f.Close())
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// plainScalar holds what can be written without quotes wherever it stands.
var plainScalar = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9/._@+#?=&%~:-]*[A-Za-z0-9/_@+#=&%~-])?$`)

// scalar writes a string in YAML, so that the core schema reads it back as one.
func scalar(s string) string {
	if plainScalar.MatchString(s) && validate.IsPlainString(s) {
		return s
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b) // a JSON string is a YAML one
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSpace(b.String())
}
