package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/dmlkv/auth-serv/configs"
	"github.com/dmlkv/auth-serv/internal/handler"
	"github.com/dmlkv/auth-serv/internal/service"
	"github.com/dmlkv/auth-serv/internal/store"
)

func main() {
	cfg := configs.LoadConfig() // загружаем конфиг

	userStore := store.NewInMemoryStore() // создаем хранилище

	userSvc := service.NewUserService(userStore, cfg.JWTSecret, cfg.TokenTTL) // создаем сервис с бизнес-логикой

	//создаем хендлеры
	http.HandleFunc("/login", handler.NewLoginHandler(userSvc).Handle)
	http.HandleFunc("/verify", handler.NewVerifyHandler(userSvc).Handle)
	http.HandleFunc("/register", handler.NewRegisterHandler(userStore).Handle)
	
	//запускаем сервак
	addr := ":" + cfg.Port
	fmt.Printf("Auth service sterted on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}


