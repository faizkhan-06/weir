package users

import (
	"errors"
	"net"
	"net/http"

	"github.com/faizkhan-06/weir/internal/httpx"
	"github.com/faizkhan-06/weir/internal/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := httpx.DecodeAndValidate(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	res, err := h.svc.Login(r.Context(), req, r.UserAgent(), clientIP(r))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			httpx.WriteError(w, r, httpx.Unauthorized("invalid email or password"))
		case errors.Is(err, ErrUserInactive):
			httpx.WriteError(w, r, httpx.Forbidden("account is disabled"))
		default:
			httpx.WriteError(w, r, err)
		}
		return
	}
	httpx.OK(w, r, newAuthResponse(res.Tokens, res.User))
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := httpx.DecodeAndValidate(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	tokens, err := h.svc.Refresh(r.Context(), req.RefreshToken, r.UserAgent(), clientIP(r))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRefreshToken):
			httpx.WriteError(w, r, httpx.Unauthorized("invalid or expired refresh token"))
		case errors.Is(err, ErrUserInactive):
			httpx.WriteError(w, r, httpx.Forbidden("account is disabled"))
		default:
			httpx.WriteError(w, r, err)
		}
		return
	}
	httpx.OK(w, r, newAuthResponse(tokens, nil))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := httpx.DecodeAndValidate(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.Logout(r.Context(), req.RefreshToken); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoContent(w)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, r, httpx.Unauthorized("not logged in"))
		return
	}

	user, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.WriteError(w, r, httpx.Unauthorized("account no longer exists"))
			return
		}
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, r, ToUserResponse(user))
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host // behind a proxy, read X-Forwarded-For only from your trusted proxy
}
