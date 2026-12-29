// Origin: nodelogicau/intentions-cli internal/mcp/state.go @ 01eb432a2fee
// (the signed state; what it holds is technes')

package mcp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/nodelogicau/technes-cli/internal/practice"
)

// purposeView marks a state that was issued to the decision view.
const purposeView = "view"

// askState is what the decision view carries between being shown a version and
// the person's answer: the version as it was, and the message they were shown.
type askState struct {
	practice.Seen
	Message string `json:"message"` // the digest of the message
	Purpose string `json:"purpose"`
}

// NewStateKey makes the key of a process, so that no client can present an
// answer to a question that this process didn't ask. It is kept only in memory.
func NewStateKey() []byte {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		panic(err)
	}
	return k
}

// messageDigest covers all of a message, so also what the view folds away.
func messageDigest(m *practice.Message) string {
	data, _ := json.Marshal(m)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (s *Server) mac(body string) string {
	m := hmac.New(sha256.New, s.stateKey)
	m.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// signState encodes a state as body.mac.
func (s *Server) signState(st askState) string {
	b, _ := json.Marshal(st)
	body := base64.RawURLEncoding.EncodeToString(b)
	return body + "." + s.mac(body)
}

// openState verifies and decodes a state that signState issued.
func (s *Server) openState(v string) (askState, bool) {
	var st askState
	body, sig, ok := strings.Cut(v, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.mac(body))) {
		return st, false
	}
	b, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || json.Unmarshal(b, &st) != nil {
		return st, false
	}
	return st, true
}
