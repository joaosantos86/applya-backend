package router

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/github"
	"github.com/joaosantos86/applya-backend/internal/http/handlers"
	"github.com/joaosantos86/applya-backend/internal/resume"
)

type githubSourceFunc func(context.Context, string) ([]github.Repository, bool, error)

func (f githubSourceFunc) ListRepositories(ctx context.Context, username string) ([]github.Repository, bool, error) {
	return f(ctx, username)
}

type githubTestCounter struct{}

func (githubTestCounter) Increment(context.Context, string, time.Time) (int64, error) {
	return 1, nil
}

func TestGitHubImportPreview(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cookies := auth.CookieConfig{}
	source := githubSourceFunc(func(_ context.Context, username string) ([]github.Repository, bool, error) {
		switch username {
		case "octocat":
			return []github.Repository{
				{ID: 1, Name: "API", URL: "https://github.com/octocat/api", Language: "Go", Homepage: "https://example.org"},
				{ID: 2, Name: "Tools", URL: "https://github.com/octocat/tools", Language: "Go", Homepage: "javascript:alert(1)"},
				{ID: 3, Name: "Fork", Fork: true},
				{ID: 4, Name: "Archived", Archived: true},
				{ID: 5, Name: "Private", Private: true},
			}, true, nil
		case "missing":
			return nil, false, github.ErrProfileNotFound
		case "quota":
			return nil, false, github.ErrRateLimited
		default:
			return nil, false, github.ErrInvalidUsername
		}
	})

	api := New(Options{
		Logger: logger,
		Auth: AuthOptions{
			RequireAuth: auth.RequireAuth(fakeFinder{user: auth.User{ID: "user-1"}}, cookies, logger),
			CSRF:        auth.NewCSRFMiddleware(nil, cookies).Handler,
		},
		Resumes: ResumeOptions{
			Handler:       handlers.NewResumeHandler(fakeResumeService{}, logger),
			GitHubPreview: handlers.GitHubImportPreview(source, auth.NewRateLimiter(githubTestCounter{}, time.Minute, 10, time.Now, logger), logger),
		},
	})

	for _, tc := range []struct {
		name          string
		username      string
		authenticated bool
		want          int
	}{
		{"sem sessão", "octocat", false, http.StatusUnauthorized},
		{"prévia", "%40octocat", true, http.StatusOK},
		{"usuário inválido", ".", true, http.StatusBadRequest},
		{"perfil inexistente", "missing", true, http.StatusNotFound},
		{"quota do GitHub", "quota", true, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/resumes/imports/github?username="+tc.username, nil)
			if tc.authenticated {
				withSession(req)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, esperado %d: %s", rec.Code, tc.want, rec.Body)
			}
			if tc.want != http.StatusOK {
				return
			}

			var preview struct {
				GitHub    string
				Projects  []resume.Project
				Skills    []resume.Skill
				Truncated bool
			}
			if err := json.NewDecoder(rec.Body).Decode(&preview); err != nil {
				t.Fatal(err)
			}
			if preview.GitHub != "https://github.com/octocat" || !preview.Truncated ||
				len(preview.Projects) != 2 || len(preview.Skills) != 1 {
				t.Fatalf("prévia inesperada: %+v", preview)
			}
			if preview.Projects[0].ID != "github-1" || preview.Projects[0].URL != "https://example.org" ||
				preview.Projects[1].URL != "" || preview.Skills[0].Name != "Go" {
				t.Fatalf("mapeamento inesperado: %+v", preview)
			}
			patch := resume.Patch{Data: &resume.DataPatch{Skills: preview.Skills, Projects: preview.Projects}}
			if err := patch.Validate(); err != nil {
				t.Fatalf("prévia incompatível com o patch: %v", err)
			}
		})
	}
}
