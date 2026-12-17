package claims

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Where says how the claims for a technes workspace would be looked up.
type Where struct {
	// GivenBy is --claims, TECHNES_CLAIMS, particulars or none.
	GivenBy string `json:"given_by"`
	Root    string `json:"root,omitempty"`
	// URL is a particulars server's base, and Token whether one is sent to it.
	URL   string `json:"url,omitempty"`
	Token *bool  `json:"token,omitempty"`
	// Note says why there is no root.
	Note string `json:"note,omitempty"`
}

// Locate says where claims would be looked up for the technes workspace at
// root, given the --claims flag, TECHNES_CLAIMS and the token. With neither,
// it asks particulars, run where lookups run it. A URL isn't contacted, and
// the token's value isn't reported. Not finding claims isn't an error; an
// http:// URL to a host other than loopback is.
func Locate(root, flag, env, token string) (Where, error) {
	for _, given := range []struct{ by, dir string }{{"--claims", flag}, {EnvClaims, env}} {
		if given.dir == "" {
			continue
		}
		base, isURL, err := Parse(given.dir)
		if err != nil {
			return Where{}, err
		}
		if isURL {
			set := strings.TrimSpace(token) != ""
			return Where{GivenBy: given.by, URL: base, Token: &set}, nil
		}
		abs, err := filepath.Abs(given.dir)
		if err != nil {
			abs = given.dir
		}
		return Where{GivenBy: given.by, Root: abs}, nil
	}
	command, err := exec.LookPath("particulars")
	if err != nil {
		return Where{GivenBy: "none", Note: "the particulars command isn't installed"}, nil
	}
	if command, err = filepath.Abs(command); err != nil {
		return Where{GivenBy: "none", Note: err.Error()}, nil
	}
	out, f := invoke(command, root, []string{"workspace", "--json"})
	switch {
	case f == nil:
	case f.timeout:
		return Where{GivenBy: "none", Note: fmt.Sprintf("particulars gave no answer in %s", Timeout)}, nil
	case f.code == 5:
		return Where{GivenBy: "none", Note: "particulars found no workspace of claims; give one with --claims or " + EnvClaims}, nil
	default:
		return Where{GivenBy: "none", Note: "particulars failed: " + f.message}, nil
	}
	var ws struct {
		Root string `json:"root"`
	}
	if err := json.Unmarshal(out, &ws); err != nil || ws.Root == "" {
		return Where{GivenBy: "none", Note: "particulars workspace gave no root"}, nil
	}
	return Where{GivenBy: "particulars", Root: ws.Root}, nil
}
