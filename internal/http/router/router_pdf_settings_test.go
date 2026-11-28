package router

import (
	"bytes"
	"compress/zlib"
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
	"github.com/joaosantos86/applya-backend/internal/settings"
)

type letterSettings struct{ fakeSettings }

func (letterSettings) Get(context.Context, string) (settings.Settings, error) {
	s := settings.Defaults()
	s.ResumeDefaults.PaperSize = "Letter"
	s.ResumeDefaults.Language = "en"
	s.ResumeDefaults.PDFFilenamePattern = "{nome}-{versao}"
	return s, nil
}
func TestPDFUsesSettings(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cookies := auth.CookieConfig{}
	h := handlers.NewResumeHandler(fakeResumeService{}, logger)
	h.SetSettingsStore(letterSettings{})
	api := New(Options{Logger: logger, AllowedOrigins: []string{testOrigin}, Auth: AuthOptions{RequireAuth: auth.RequireAuth(fakeFinder{user: auth.User{ID: "id"}}, cookies, logger), CSRF: auth.NewCSRFMiddleware([]string{testOrigin}, cookies).Handler}, Resumes: ResumeOptions{Handler: h, PDFLimiter: auth.NewRateLimiter(exportCount(1), time.Minute, 10, time.Now, logger)}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/resumes/export/pdf", strings.NewReader(`{"personal":{"full_name":"Ana"},"summary":"About me","version_name":"../x\n"}`))
	withSession(req)
	withCSRF(req)
	req.Header.Set("Origin", testOrigin)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "/MediaBox [0 0 612.00 792.00]") {
		t.Fatal("expected Letter")
	}
	found := false
	pdf := rec.Body.Bytes()
	for len(pdf) > 0 {
		start := bytes.Index(pdf, []byte("\nstream\n"))
		if start < 0 {
			break
		}
		pdf = pdf[start+len("\nstream\n"):]
		end := bytes.Index(pdf, []byte("\nendstream"))
		if end < 0 {
			break
		}
		reader, err := zlib.NewReader(bytes.NewReader(pdf[:end]))
		if err == nil {
			data, readErr := io.ReadAll(reader)
			_ = reader.Close()
			if readErr == nil && bytes.Contains(data, []byte{0, 'P', 0, 'r', 0, 'o', 0, 'f', 0, 'e', 0, 's', 0, 's', 0, 'i', 0, 'o', 0, 'n', 0, 'a', 0, 'l', 0, ' ', 0, 'S', 0, 'u', 0, 'm', 0, 'm', 0, 'a', 0, 'r', 0, 'y'}) {
				found = true
			}
		}
		pdf = pdf[end+len("\nendstream"):]
	}
	if !found {
		t.Fatal("PDF nao aplicou o idioma ingles das preferencias")
	}
	disposition := rec.Header().Get("Content-Disposition")
	if !strings.Contains(disposition, `filename="Ana-x.pdf"`) || strings.ContainsAny(disposition, "\r\n/") {
		t.Fatalf("unsafe filename: %s", disposition)
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Expose-Headers"), "Content-Disposition") {
		t.Fatal("header not exposed")
	}
}
