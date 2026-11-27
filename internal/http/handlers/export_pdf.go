package handlers

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/http/response"
	"github.com/joaosantos86/applya-backend/internal/resume"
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
		var document resume.DataPatch
		if err := decodeResumeJSON(w, r, &document); err != nil {
			h.writeDecodeError(w, r, err)
			return
		}
		pdf, err := resume.ExportPDF(document)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="curriculo.pdf"`)
		w.Header().Set("Content-Length", strconv.Itoa(len(pdf)))
		_, _ = w.Write(pdf)
	}
}
