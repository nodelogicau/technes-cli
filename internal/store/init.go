package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// Attributes is the line that keeps git from converting a skill's files, which
// would change their digests.
const Attributes = "skills/** -text"

// Initialised is what Init made.
type Initialised struct {
	Root    string   `json:"root"`
	ID      string   `json:"id"`
	Person  string   `json:"person"`
	Created []string `json:"created"`
	// AddAttributes is the line to add to a .gitattributes that was there.
	AddAttributes string `json:"add_to_gitattributes,omitempty"`
	// Pointer is the .technes written beside, with init --pointer.
	Pointer *Pointer `json:"pointer,omitempty"`
}

// Init makes a workspace for one person.
func Init(dir, person string) (*Initialised, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{Marker, "SKILL.md", "index.yaml", "index", "acts", "skills"} {
		p := filepath.Join(root, name)
		if info, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		} else if info.IsDir() {
			if entries, err := os.ReadDir(p); err != nil {
				return nil, err
			} else if len(entries) == 0 {
				continue
			}
		}
		return nil, apperr.Refused("%s already has %s; init makes a new workspace and changes nothing that is there", root, name)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	out := &Initialised{Root: root, ID: id.String(), Person: person}
	for _, d := range []string{"skills", "acts"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			return nil, err
		}
		out.Created = append(out.Created, d+"/")
	}

	attributes := filepath.Join(root, ".gitattributes")
	switch data, err := os.ReadFile(attributes); {
	case errors.Is(err, fs.ErrNotExist):
		if err := writeFile(attributes, []byte("# A converted file has another digest, and so no standing.\n"+Attributes+"\n")); err != nil {
			return nil, err
		}
		out.Created = append(out.Created, ".gitattributes")
	case err != nil:
		return nil, err
	case !slices.ContainsFunc(strings.Split(string(data), "\n"), func(l string) bool { return strings.TrimSpace(l) == Attributes }):
		out.AddAttributes = Attributes
	}

	if err := writeFile(filepath.Join(root, "index.yaml"), encodeRoot(nil, nil)); err != nil {
		return nil, err
	}
	// The marker is last: until it is there, this isn't a workspace.
	marker := fmt.Sprintf("format: %s\nworkspace:\n  id: %s\nperson: %s\n", validate.Profile, id, scalar(person))
	if err := writeFile(filepath.Join(root, Marker), []byte(marker)); err != nil {
		return nil, err
	}
	out.Created = append(out.Created, "index.yaml", Marker)
	return out, nil
}
