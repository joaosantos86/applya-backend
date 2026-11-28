package router

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/http/handlers"
	"github.com/joaosantos86/applya-backend/internal/settings"
)

type fakeSettings struct{}

func (fakeSettings) Get(context.Context, string) (settings.Settings, error) {
	return settings.Defaults(), nil
}
func (fakeSettings) Patch(_ context.Context, _ string, p map[string]any) (settings.Settings, error) {
	return settings.Defaults(), nil
}

type accountFake struct {
	*fakeService
	err error
}

func (f accountFake) UpdateAccount(context.Context, string, string, string, auth.AccountPatch) (auth.PublicUser, error) {
	return auth.PublicUser{Name: "Ana"}, f.err
}
func (f accountFake) ChangePassword(context.Context, string, string, string, string, string) error {
	return f.err
}
func (f accountFake) DeleteAccount(context.Context, string, string, string, string, string) error {
	return f.err
}
func TestAccountRoutes(t *testing.T) {
	cases := []struct {
		method, path, body string
		session, csrf      bool
		err                error
		want               int
	}{
		{"PATCH", "/api/v1/auth/me", `{"name":"Ana"}`, true, true, nil, 200},
		{"PATCH", "/api/v1/auth/me", `{"email":"taken@example.com","current_password":"x"}`, true, true, auth.ErrEmailTaken, 409},
		{"POST", "/api/v1/auth/change-password", `{"current_password":"bad","new_password":"password"}`, true, true, auth.ErrCurrentPassword, 400},
		{"POST", "/api/v1/auth/change-password", `{}`, true, true, auth.RateLimitError{RetryAfter: time.Minute}, 429},
		{"DELETE", "/api/v1/auth/me", `{"password":"x","confirmation":"a"}`, true, true, nil, 204},
		{"PATCH", "/api/v1/auth/me", `{}`, false, true, nil, 401},
		{"DELETE", "/api/v1/auth/me", `{}`, true, false, nil, 403},
	}
	for _, tc := range cases {
		t.Run(tc.method+tc.path+string(rune(tc.want)), func(t *testing.T) {
			api := newAuthRouter(accountFake{fakeService: &fakeService{}, err: tc.err}, fakeFinder{user: auth.User{ID: "id"}})
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.session {
				withSession(req)
			}
			if tc.csrf {
				withCSRF(req)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("%d %s", rec.Code, rec.Body.String())
			}
			if tc.want == 429 && rec.Header().Get("Retry-After") == "" {
				t.Fatal("Retry-After missing")
			}
			if tc.want == 204 && len(rec.Result().Cookies()) == 0 {
				t.Fatal("session cookie not cleared")
			}
		})
	}
}
func TestSettingsRoutes(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cookies := auth.CookieConfig{}
	api := New(Options{Logger: logger, Auth: AuthOptions{RequireAuth: auth.RequireAuth(fakeFinder{user: auth.User{ID: "id"}}, cookies, logger), CSRF: auth.NewCSRFMiddleware([]string{testOrigin}, cookies).Handler}, Settings: handlers.NewSettingsHandler(fakeSettings{}, logger)})
	for _, tc := range []struct {
		method, body  string
		session, csrf bool
		want          int
	}{{"GET", "", true, false, 200}, {"GET", "", false, false, 401}, {"PATCH", `{"editor":{"autosave":false}}`, true, true, 200}, {"PATCH", `{"editor":{"nope":true}}`, true, true, 400}, {"PATCH", `{}`, true, false, 403}} {
		t.Run(tc.method+tc.body+string(rune(tc.want)), func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/settings", strings.NewReader(tc.body))
			if tc.session {
				withSession(req)
			}
			if tc.csrf {
				withCSRF(req)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("%d %s", rec.Code, rec.Body.String())
			}
			if tc.want == 400 && !strings.Contains(rec.Body.String(), `"validation_error"`) {
				t.Fatal(rec.Body.String())
			}
		})
	}
}
