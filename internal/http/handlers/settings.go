package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/http/response"
	"github.com/joaosantos86/applya-backend/internal/settings"
)

type SettingsStore interface {
	Get(context.Context, string) (settings.Settings, error)
	Patch(context.Context, string, map[string]any) (settings.Settings, error)
}
type SettingsHandler struct {
	store  SettingsStore
	logger *slog.Logger
}

func NewSettingsHandler(store SettingsStore, logger *slog.Logger) *SettingsHandler {
	return &SettingsHandler{store, logger}
}
func (h *SettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeUnauthenticated(w, r)
		return
	}
	result, err := h.store.Get(r.Context(), u.ID)
	if err != nil {
		response.InternalError(w, r, h.logger, err, middleware.GetReqID(r.Context()))
		return
	}
	_ = response.JSON(w, 200, map[string]any{"settings": result})
}
func (h *SettingsHandler) Patch(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeUnauthenticated(w, r)
		return
	}
	var raw json.RawMessage
	err := decodeJSON(w, r, &raw)
	var patch map[string]any
	if err == nil {
		patch, err = settings.ValidatePatch(raw)
	}
	if err != nil {
		_ = response.Error(w, 400, "validation_error", "Preferências inválidas.", middleware.GetReqID(r.Context()))
		return
	}
	result, err := h.store.Patch(r.Context(), u.ID, patch)
	if err != nil {
		response.InternalError(w, r, h.logger, err, middleware.GetReqID(r.Context()))
		return
	}
	_ = response.JSON(w, 200, map[string]any{"settings": result})
}
