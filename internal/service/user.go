package service

import (
	"errors"
	"time"

	"github.com/dmlkv/auth-serv/internal/store"
	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidCredentials = errors.New("Invalid username or password")
	ErrInvalidToken       = errors.New("Invalid or expired token")
)

//интерфейс для бизнес-логики
type UserService interface {
	ValidateCredentials(username, password string) (bool, error)
	GenerateToken(username string) (string, error)
	RefreshToken(token string) (string, error)
}

//данные внутри jwt-токена
type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// конкретная реализация UserService
type userService struct {
	store store.UserStore
	jwtSecret []byte
	tokenTTL time.Duration
}

//конструктор для userService
func NewUserService(s store.UserStore, jwtSecret string, ttl time.Duration) UserService {
	return &userService{
		store: s,
		jwtSecret: []byte(jwtSecret),
		tokenTTL: ttl,
	}
}

//проверка логина и пароля
func (s *userService) ValidateCredentials(username, password string) (bool, error) {
	user, err := s.store.Get(username)
	if err != nil {
		//пользователь не найден - false
		return false, ErrInvalidCredentials
	}

	//сравниваем пароль
	if user.Password != password {
		return false, ErrInvalidCredentials
	}

	return true, nil
}

//создание нового токена для пользователя
func (s *userService) GenerateToken(username string) (string, error) {
	now := time.Now()

	claims := Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:  username, //кому выдан токен
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)), //когда токен истекает
			IssuedAt: jwt.NewNumericDate(now), //когда токен был создан
		},
	}
	//создание токена с HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	//подпись секретным ключом
	return token.SignedString(s.jwtSecret)
}

//проверяем токен и выдаем новый с продленным сроком
func (s *userService) RefreshToken(tokenString string) (string, error) {
	claims := &Claims{}
	//парсим токен и проверяем подпись
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		//проверяем что алгоритм подписи - HS256, а не 'none'
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return "", ErrInvalidToken
	}
	//токен валиден, выдаем новый
	return s.GenerateToken(claims.Username)
}