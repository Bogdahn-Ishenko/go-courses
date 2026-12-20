package main

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestInitDB(t *testing.T) {
	if _, err := InitDB("postgres://invalid:invalid@127.0.0.1:1/bad?sslmode=disable"); err == nil {
		t.Fatal("Ожидалась ошибка при подключении к недоступной БД")
	}

	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("app_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("Ошибка запуска контейнера PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		_ = testcontainers.TerminateContainer(pgContainer)
	})

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("Ошибка получения строки подключения: %v", err)
	}

	db, err := InitDB(dsn)
	if err != nil {
		t.Fatalf("Ошибка инициализации БД в InitDB: %v", err)
	}
	defer db.Close()
}