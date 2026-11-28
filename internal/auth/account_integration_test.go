//go:build integration

package auth

import (
	"context"
	"errors"
	"testing"
)

func TestAccountLifecycleIntegration(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	c := &captureSender{}
	svc := newTestService(c)
	u := registerAndVerify(t, svc, c, "Ana", "ana@example.com", "SenhaForte#123")
	registerAndVerify(t, svc, c, "Bia", "bia@example.com", "SenhaForte#123")
	_, session, err := svc.Login(ctx, u.Email, "SenhaForte#123", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := svc.Login(ctx, u.Email, "SenhaForte#123", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	email := "bia@example.com"
	if _, err = svc.UpdateAccount(ctx, u.ID, session, "127.0.0.1", AccountPatch{Email: &email, CurrentPassword: "SenhaForte#123"}); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate: %v", err)
	}
	email = "new@example.com"
	if _, err = svc.UpdateAccount(ctx, u.ID, session, "127.0.0.1", AccountPatch{Email: &email, CurrentPassword: "incorrect"}); !errors.Is(err, ErrCurrentPassword) {
		t.Fatalf("password: %v", err)
	}
	changed, err := svc.UpdateAccount(ctx, u.ID, session, "127.0.0.1", AccountPatch{Email: &email, CurrentPassword: "SenhaForte#123"})
	if err != nil || changed.EmailVerified || changed.Email != email {
		t.Fatalf("update: %+v %v", changed, err)
	}
	if len(c.msgs) == 0 || c.msgs[len(c.msgs)-1].To != "ana@example.com" {
		t.Fatal("old address did not receive notification")
	}
	if err = svc.ResendVerification(ctx, email); err != nil {
		t.Fatal(err)
	}
	if err = svc.ChangePassword(ctx, u.ID, session, "127.0.0.1", "SenhaForte#123", "OutraSenha#123"); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.sessions.FindUser(ctx, other); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("other session: %v", err)
	}
	if _, err = svc.sessions.FindUser(ctx, session); err != nil {
		t.Fatalf("current session: %v", err)
	}
	if _, err = testPool.Exec(ctx, `INSERT INTO user_settings(user_id,data) VALUES($1,'{}')`, u.ID); err != nil {
		t.Fatal(err)
	}
	if err = svc.DeleteAccount(ctx, u.ID, session, "127.0.0.1", "OutraSenha#123", email); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"users", "sessions", "auth_tokens", "user_settings"} {
		var count int
		query := "SELECT count(*) FROM " + table + " WHERE "
		if table == "users" {
			query += "id=$1"
		} else {
			query += "user_id=$1"
		}
		if err = testPool.QueryRow(ctx, query, u.ID).Scan(&count); err != nil || count != 0 {
			t.Fatalf("%s count=%d err=%v", table, count, err)
		}
	}
}
