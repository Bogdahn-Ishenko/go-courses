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
	ErrorInitializationBD      = errors.New("Ошибка инициализации базы данных")
	ErrorRedisConnection       = errors.New("Ошибка подключения к redis")
	ErrorBuildRedisIndex       = errors.New("Ошибка построения поискового индекса Redis")
	ErrorSynchronization       = errors.New("Ошибка синхронизации")
	ErrorEmptySearchQuery      = errors.New("Параметр запроса 'q' не должен быть пустым")
)
