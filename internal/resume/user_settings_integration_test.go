//go:build integration

package resume

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/joaosantos86/applya-backend/internal/settings"
)

func TestSettingsConcurrentPatch(t *testing.T) {
	ctx := context.Background()
	id := newTestUser(t)
	store := settings.NewStore(testPool)
	initial, err := store.Get(ctx, id)
	if err != nil || !initial.Editor.Autosave || initial.ResumeDefaults.PaperSize != "A4" {
		t.Fatalf("defaults: %+v %v", initial, err)
	}
	patches := []string{`{"editor":{"autosave":false}}`, `{"resume_defaults":{"paper_size":"Letter"}}`}
	errs := make(chan error, len(patches))
	var wg sync.WaitGroup
	for _, value := range patches {
		value := value
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, e := settings.ValidatePatch(json.RawMessage(value))
			if e == nil {
				_, e = store.Patch(ctx, id, p)
			}
			errs <- e
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	result, err := store.Get(ctx, id)
	if err != nil || result.Editor.Autosave || result.ResumeDefaults.PaperSize != "Letter" {
		t.Fatalf("result: %+v %v", result, err)
	}
}
