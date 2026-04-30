package store

import "errors"

var ErrUserNotFound = errors.New("user not found")

//модель пользователя
type User struct {
	Username string
	Password string
}

//интерфейс хранилища
type UserStore interface {
	Get(username string) (User, error)
	Save(user User) error
}