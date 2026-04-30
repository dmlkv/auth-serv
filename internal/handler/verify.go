package handler

import (
	"net/http"
	"strings"

	"github.com/dmlkv/auth-serv/internal/service"
)

type VerifyHandler struct {
	svc service.UserService
}

func NewVerifyHandler(svc service.UserService) *VerifyHandler {
	return &VerifyHandler{svc: svc}
}

func (h *VerifyHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	//читаем заголовок Authorization
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing authorization header", http.StatusUnauthorized)
		return
	}

	//проверяем что схема именно Bearer
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
		return
	}

	tokenString := parts[1]

	//проверяем токен
	newToken, err := h.svc.RefreshToken(tokenString)
	if err != nil {
		http.Error(w, "invalid or expired token", http.StatusUnauthorized)
		return
	}

	//отправляем новый токен в ответе
	w.Header().Set("Authorization", "Bearer "+newToken)
	w.WriteHeader(http.StatusOK)
}
