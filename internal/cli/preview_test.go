package cli

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

func (e *env) preview(r store.DraftRequest) *store.Previewed {
	e.t.Helper()
	if r.Source.Author == "" {
		r.Source = store.Source{Author: ada}
	}
	if r.Standing == "" {
		r.Standing = "drafted"
	}
	p, err := store.Preview(e.root, func() time.Time { return e.now }, r)
	if err != nil {
		e.t.Fatal(err)
	}
	if len(p.Breaches) > 0 {
		e.t.Fatalf("breaches: %+v", p.Breaches)
	}
	return p
}

// Whatever would change what is written changes the digest that was shown.
func TestThePreviewsDigestCoversWhatIsWritten(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("a", "Do it.")
	base := e.preview(store.DraftRequest{Dir: dir})
	if base.Version == nil || base.Workspace == nil || len(base.Files) != 2 || base.Version.Skill != "a/v1/a" {
		t.Fatalf("the preview has no version in place: %+v", base)
	}
	before := snapshot(t, e.root)

	if p := e.preview(store.DraftRequest{Dir: dir, RestsOn: []string{c1}}); p.Digest == base.Digest {
		t.Error("a reason doesn't change the digest")
	}
	write(t, filepath.Join(dir, "x.txt"), "x")
	if p := e.preview(store.DraftRequest{Dir: dir}); p.Digest == base.Digest {
		t.Error("a file doesn't change the digest")
	}
	removeIfThere(t, filepath.Join(dir, "x.txt"))
	if p := e.preview(store.DraftRequest{Dir: dir}); p.Digest != base.Digest {
		t.Error("the same files give another digest")
	}
	same(t, before, snapshot(t, e.root))

	e.draft("a", "Do it.")
	p := e.preview(store.DraftRequest{Dir: dir})
	if p.Digest == base.Digest || p.Supersedes == "" || p.Version.Skill != "a/v2/a" {
		t.Errorf("a predecessor doesn't change the digest: %+v", p)
	}
}

func TestADraftOfAnotherStandingHasTheDigestPreviewed(t *testing.T) {
	for _, standing := range []string{"standing", "trial"} {
		e := newEnv(t)
		e.init()
		dir := e.source("a", "Do it.")
		r := store.DraftRequest{Dir: dir, Standing: standing, Source: store.Source{Author: ada}}
		shown := e.preview(r).Digest
		r.Check = func(_ *validate.Workspace, _, digest string) error {
			if digest != shown {
				return apperr.Refused("not as shown")
			}
			return nil
		}
		w, err := store.Draft(e.root, func() time.Time { return e.now }, r)
		if err != nil {
			t.Fatal(err)
		}
		if *w.Version.Digest != shown || !w.Version.Is(standing) || w.Version.Decision == nil {
			t.Errorf("%s: %s is %v", standing, *w.Version.Digest, *w.Version.Standing)
		}
		e.clean()
	}
}
