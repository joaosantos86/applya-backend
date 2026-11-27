package router

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/http/handlers"
	"github.com/joaosantos86/applya-backend/internal/resume"
)

type exportCount int64

func (c exportCount) Increment(context.Context, string, time.Time) (int64, error) {
	return int64(c), nil
}

func TestPDFExport(t *testing.T) {
	for _, tc := range []struct {
		name, body    string
		session, csrf bool
		count         exportCount
		want          int
	}{
		{"sucesso", `{"personal":{"full_name":"João"},"summary":"Engenharia 🚀"}`, true, true, 1, 200},
		{"sem sessão", "{}", false, true, 1, 401},
		{"sem CSRF", "{}", true, false, 1, 403},
		{"documento vazio", "{}", true, true, 1, 400},
		{"URL inválida", `{"personal":{"website":"file:///tmp/x"}}`, true, true, 1, 400},
		{"campo desconhecido", `{"user_id":"outro"}`, true, true, 1, 400},
		{"corpo grande", `{"summary":"` + strings.Repeat("x", resume.MaxResumeBodyBytes) + `"}`, true, true, 1, 413},
		{"limite", `{"summary":"Resumo"}`, true, true, 11, 429},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			cookies := auth.CookieConfig{}
			api := New(Options{Logger: logger, Auth: AuthOptions{
				RequireAuth: auth.RequireAuth(fakeFinder{user: auth.User{ID: "user-1"}}, cookies, logger),
				CSRF:        auth.NewCSRFMiddleware([]string{testOrigin}, cookies).Handler,
			}, Resumes: ResumeOptions{
				Handler:    handlers.NewResumeHandler(fakeResumeService{}, logger),
				PDFLimiter: auth.NewRateLimiter(tc.count, time.Minute, 10, time.Now, logger),
			}})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/resumes/export/pdf", strings.NewReader(tc.body))
			if tc.session {
				withSession(req)
			}
			if tc.csrf {
				withCSRF(req)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status %d, esperado %d", rec.Code, tc.want)
			}
			if tc.want == 429 && rec.Header().Get("Retry-After") == "" {
				t.Fatal("falta Retry-After")
			}
			if tc.want == 200 && (rec.Header().Get("Content-Type") != "application/pdf" || rec.Header().Get("Content-Disposition") != `attachment; filename="curriculo.pdf"` || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(rec.Body.Bytes()), []byte("%%EOF"))) {
				t.Fatal("download de PDF inválido")
			}
		})
	}
}
