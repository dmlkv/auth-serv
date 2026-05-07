package handler

import (
	"net/http"

	"github.com/dmlkv/auth-serv/internal/store"
)

type RegisterHandler struct {
	store store.UserStore
}

func NewRegisterHandler(s store.UserStore) *RegisterHandler {
	return &RegisterHandler{store: s}
}

func (h *RegisterHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username, password, ok := r.BasicAuth()
	if !ok {
		http.Error(w, "missing or invalid authorization header", http.StatusUnauthorized)
		return
	}
	//Сохраняем пользователя в хранилище
	err := h.store.Save(store.User{
		Username: username,
		Password: password,
	})
	if err != nil {
		http.Error(w, "failed to register user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}