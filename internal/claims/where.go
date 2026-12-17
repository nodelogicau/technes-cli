package claims

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
)

// Where says how the claims for a technes workspace would be looked up.
type Where struct {
	// GivenBy is --claims, TECHNES_CLAIMS, particulars or none.
	GivenBy string `json:"given_by"`
	Root    string `json:"root,omitempty"`
	// Note says why there is no root.
	Note string `json:"note,omitempty"`
}

// Locate says where claims would be looked up for the technes workspace at
// root, given the --claims flag and TECHNES_CLAIMS. With neither, it asks
// particulars, run where lookups run it. Not finding claims isn't an error.
func Locate(root, flag, env string) Where {
	for _, given := range []struct{ by, dir string }{{"--claims", flag}, {EnvClaims, env}} {
		if given.dir == "" {
			continue
		}
		abs, err := filepath.Abs(given.dir)
		if err != nil {
			abs = given.dir
		}
		return Where{GivenBy: given.by, Root: abs}
	}
	command, err := exec.LookPath("particulars")
	if err != nil {
		return Where{GivenBy: "none", Note: "the particulars command isn't installed"}
	}
	if command, err = filepath.Abs(command); err != nil {
		return Where{GivenBy: "none", Note: err.Error()}
	}
	out, f := invoke(command, root, []string{"workspace", "--json"})
	switch {
	case f == nil:
	case f.timeout:
		return Where{GivenBy: "none", Note: fmt.Sprintf("particulars gave no answer in %s", Timeout)}
	case f.code == 5:
		return Where{GivenBy: "none", Note: "particulars found no workspace of claims; give one with --claims or " + EnvClaims}
	default:
		return Where{GivenBy: "none", Note: "particulars failed: " + f.message}
	}
	var ws struct {
		Root string `json:"root"`
	}
	if err := json.Unmarshal(out, &ws); err != nil || ws.Root == "" {
		return Where{GivenBy: "none", Note: "particulars workspace gave no root"}
	}
	return Where{GivenBy: "particulars", Root: ws.Root}
}
