package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/joaosantos86/applya-backend/internal/auth"
	"github.com/joaosantos86/applya-backend/internal/http/response"
)

type accountService interface {
	UpdateAccount(context.Context, string, string, string, auth.AccountPatch) (auth.PublicUser, error)
	ChangePassword(context.Context, string, string, string, string, string) error
	DeleteAccount(context.Context, string, string, string, string, string) error
}

func (h *AuthHandler) accountError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrCurrentPassword):
		_ = response.Error(w, 400, "current_password_invalid", "Senha atual incorreta.", middleware.GetReqID(r.Context()))
	case errors.Is(err, auth.ErrConfirmation):
		_ = response.Error(w, 400, "confirmation_invalid", "Confirmação inválida.", middleware.GetReqID(r.Context()))
	case errors.Is(err, auth.ErrSessionNotFound):
		writeUnauthenticated(w, r)
	default:
		h.writeServiceError(w, r, err)
	}
}
func (h *AuthHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeUnauthenticated(w, r)
		return
	}
	token, _ := auth.SessionTokenFromRequest(r)
	var p auth.AccountPatch
	if err := decodeJSON(w, r, &p); err != nil {
		writeBadRequest(w, r, err.Error())
		return
	}
	svc, ok := h.service.(accountService)
	if !ok {
		response.InternalError(w, r, h.logger, errors.New("serviço de conta indisponível"), middleware.GetReqID(r.Context()))
		return
	}
	result, err := svc.UpdateAccount(r.Context(), u.ID, token, clientIP(r), p)
	if err != nil {
		h.accountError(w, r, err)
		return
	}
	_ = response.JSON(w, 200, userResponse{User: result})
}
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeUnauthenticated(w, r)
		return
	}
	token, _ := auth.SessionTokenFromRequest(r)
	var p struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if err := decodeJSON(w, r, &p); err != nil {
		writeBadRequest(w, r, err.Error())
		return
	}
	svc, ok := h.service.(accountService)
	if !ok {
		response.InternalError(w, r, h.logger, errors.New("serviço de conta indisponível"), middleware.GetReqID(r.Context()))
		return
	}
	if err := svc.ChangePassword(r.Context(), u.ID, token, clientIP(r), p.Current, p.New); err != nil {
		h.accountError(w, r, err)
		return
	}
	_ = response.JSON(w, 200, messageResponse{Message: "Senha alterada com sucesso."})
}
func (h *AuthHandler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeUnauthenticated(w, r)
		return
	}
	token, _ := auth.SessionTokenFromRequest(r)
	var p struct {
		Password     string `json:"password"`
		Confirmation string `json:"confirmation"`
	}
	if err := decodeJSON(w, r, &p); err != nil {
		writeBadRequest(w, r, err.Error())
		return
	}
	svc, ok := h.service.(accountService)
	if !ok {
		response.InternalError(w, r, h.logger, errors.New("serviço de conta indisponível"), middleware.GetReqID(r.Context()))
		return
	}
	if err := svc.DeleteAccount(r.Context(), u.ID, token, clientIP(r), p.Password, p.Confirmation); err != nil {
		h.accountError(w, r, err)
		return
	}
	auth.ClearSessionCookie(w, h.cookies)
	if h.logger != nil {
		h.logger.InfoContext(r.Context(), "conta excluída", slog.String("request_id", middleware.GetReqID(r.Context())))
	}
	w.WriteHeader(http.StatusNoContent)
}
