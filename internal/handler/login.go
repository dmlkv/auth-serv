package handler

import (
	"net/http"

	"github.com/dmlkv/auth-serv/internal/service"
)

type LoginHandler struct {
	svc service.UserService
}

func NewLoginHandler(svc service.UserService) *LoginHandler {
	return &LoginHandler{svc: svc}
}

func (h *LoginHandler) Handle(w http.ResponseWriter, r *http.Request) {
	//только POST
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	//читаем BasicAuth из заголовка
	username, password, ok := r.BasicAuth()
	if !ok {
		//Заголовок отсутствует или некорректен
		w.Header().Set("WWW-Authenticate", `Basic realm="auth-service"`)
		http.Error(w, "missing or invalid authorization header", http.StatusUnauthorized)
		return
	}

	//проверяем учетные данные
	valid, err := h.svc.ValidateCredentials(username, password)
	if err != nil || !valid {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	//генерируем JWT
	token, err := h.svc.GenerateToken(username)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	//отправляем токен в ответе
	w.Header().Set("Authorization", "Bearer "+token)
	w.WriteHeader(http.StatusOK)
}