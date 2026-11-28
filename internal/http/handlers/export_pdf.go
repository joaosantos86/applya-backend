package handlers

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/http/response"
	"github.com/joaosantos86/applya-backend/internal/resume"
	"github.com/joaosantos86/applya-backend/internal/settings"
)

// ExportPDF usa o mesmo limite de corpo e as mesmas regras de seção do editor.
func (h *ResumeHandler) ExportPDF(limiter *auth.RateLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFromContext(r.Context())
		if !ok {
			writeUnauthenticated(w, r)
			return
		}
		if err := limiter.Allow(r.Context(), "pdf:"+user.ID); err != nil {
			var rate auth.RateLimitError
			if errors.As(err, &rate) {
				w.Header().Set("Retry-After", strconv.Itoa(max(1, int(math.Ceil(rate.RetryAfter.Seconds())))))
				_ = response.Error(w, http.StatusTooManyRequests, response.CodeRateLimited, "aguarde antes de exportar novamente", middleware.GetReqID(r.Context()))
				return
			}
			h.writeError(w, r, err)
			return
		}
		var request struct {
			resume.DataPatch
			PaperSize   json.RawMessage `json:"paper_size"`
			VersionName string          `json:"version_name"`
		}
		if err := decodeResumeJSON(w, r, &request); err != nil {
			h.writeDecodeError(w, r, err)
			return
		}
		preferences := settings.Defaults()
		if h.settings != nil {
			var err error
			preferences, err = h.settings.Get(r.Context(), user.ID)
			if err != nil {
				h.writeError(w, r, err)
				return
			}
		}
		paperSize := preferences.ResumeDefaults.PaperSize
		if len(request.PaperSize) != 0 {
			if string(request.PaperSize) == "null" || json.Unmarshal(request.PaperSize, &paperSize) != nil {
				h.writeError(w, r, resume.NewValidationError("tamanho de papel inválido"))
				return
			}
		}
		pdf, err := resume.ExportPDFWithOptions(request.DataPatch, paperSize, preferences.ResumeDefaults.Language)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		name := ""
		if request.Personal != nil {
			name = request.Personal.FullName
		}
		filename := pdfFilename(preferences.ResumeDefaults.PDFFilenamePattern, name, request.VersionName, time.Now())
		ascii := strings.Map(func(r rune) rune {
			if r > 126 {
				return '_'
			}
			return r
		}, filename)
		w.Header().Set("Content-Disposition", `attachment; filename="`+ascii+`"; filename*=UTF-8''`+url.PathEscape(filename))
		w.Header().Set("Content-Length", strconv.Itoa(len(pdf)))
		_, _ = w.Write(pdf)
	}
}

// pdfFilename aplica os placeholders e remove caracteres perigosos para arquivos e headers.
func pdfFilename(pattern, name, version string, now time.Time) string {
	clean := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|.`, r) {
				return -1
			}
			return r
		}, s)
	}
	pattern = strings.NewReplacer("{nome}", clean(name), "{versao}", clean(version), "{data}", now.Format("2006-01-02")).Replace(pattern)
	pattern = strings.Trim(clean(pattern), " ")
	runes := []rune(pattern)
	if len(runes) > 180 {
		pattern = string(runes[:180])
	}
	if pattern == "" {
		pattern = "Curriculo"
	}
	return pattern + ".pdf"
}
