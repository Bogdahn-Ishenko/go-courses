package domain

import (
	"errors"
)

var (
	ErrorMoviesNotFound        = errors.New("Фильмы отсутствуют")
	ErrorInvalidArgument       = errors.New("Переданы невалидные аргументы")
	ErrorMethodNotAllowed      = errors.New("Метод не поддерживается")
	ErrorInvalidQueryToParam   = errors.New("Параметр запроса 'to' должен быть числом")
	ErrorInvalidQueryFromParam = errors.New("Параметр запроса 'from' должен быть числом")
	ErrorInvalidRange          = errors.New("Указан некорректный диапазон значений 'from' и 'to'")
)
