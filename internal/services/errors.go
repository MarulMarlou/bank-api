package services

import "errors"

var (
	ErrInsufficientFunds = errors.New("недостаточно средств")
	ErrAccountNotFound   = errors.New("счёт не найден")
	ErrUserExists        = errors.New("пользователь с таким email или username уже существует")
	ErrInvalidPassword   = errors.New("неверные учетные данные")
	ErrCardNotFound      = errors.New("карта не найдена")
)
