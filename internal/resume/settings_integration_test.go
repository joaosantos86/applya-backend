//go:build integration

package resume

import (
	"context"
	"testing"
)

func TestVersionUsesContactDefaults(t *testing.T) {
	ctx := context.Background()
	user := newTestUser(t)
	svc := newTestService()
	if _, err := svc.EnsureBase(ctx, user); err != nil {
		t.Fatal(err)
	}
	personal := PersonalInfo{LinkedIn: "https://example.com/existing"}
	if _, err := svc.UpdateBase(ctx, user, Patch{Data: &DataPatch{Personal: &personal}}); err != nil {
		t.Fatal(err)
	}
	if _, err := testPool.Exec(ctx, `INSERT INTO user_settings(user_id,data) VALUES($1::text::uuid, '{"resume_defaults":{"contact":{"linkedin":"https://example.com/new","github":"https://github.com/user","website":"https://example.com"}}}')`, user); err != nil {
		t.Fatal(err)
	}
	version, err := svc.CreateVersion(ctx, user, "Backend")
	if err != nil {
		t.Fatal(err)
	}
	if version.Data.Personal.LinkedIn != personal.LinkedIn || version.Data.Personal.GitHub != "https://github.com/user" || version.Data.Personal.Website != "https://example.com" {
		t.Fatalf("personal: %+v", version.Data.Personal)
	}
	if _, err = testPool.Exec(ctx, `DELETE FROM users WHERE id=$1::text::uuid`, user); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = testPool.QueryRow(ctx, `SELECT count(*) FROM resumes WHERE user_id=$1::text::uuid`, user).Scan(&count); err != nil || count != 0 {
		t.Fatalf("cascade count=%d err=%v", count, err)
	}
}
