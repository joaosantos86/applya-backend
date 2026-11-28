//go:build integration

package auth

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestAccountRateLimitIntegration(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	c := &captureSender{}
	svc := newTestService(c)
	u := registerAndVerify(t, svc, c, "Ana", "ana-limit@example.com", "SenhaForte#123")
	_, session, err := svc.Login(ctx, u.Email, "SenhaForte#123", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		err = svc.ChangePassword(ctx, u.ID, session, fmt.Sprintf("192.0.2.%d", i), "bad", "NovaSenha#123")
		if !errors.Is(err, ErrCurrentPassword) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	err = svc.ChangePassword(ctx, u.ID, session, "192.0.2.99", "bad", "NovaSenha#123")
	var limited RateLimitError
	if !errors.As(err, &limited) {
		t.Fatalf("expected rate limit: %v", err)
	}
}
