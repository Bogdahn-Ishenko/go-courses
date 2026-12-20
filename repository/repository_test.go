package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"go-courses/domain"
	"go-courses/repository"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupPostgres(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("movies_test"),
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
		t.Fatalf("Ошибка получения строки подключения PostgreSQL: %v", err)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("Ошибка открытия соединения с БД: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	migrationsDir := filepath.Join("..", "cmd", "app", "migrations")
	goose.SetBaseFS(os.DirFS(migrationsDir))
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("Ошибка установки диалекта goose: %v", err)
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("Ошибка применения миграций: %v", err)
	}

	return db
}

func setupRedis(t *testing.T) *redis.Client {
	t.Helper()
	ctx := context.Background()

	redisContainer, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatalf("Ошибка запуска контейнера Redis: %v", err)
	}
	t.Cleanup(func() {
		_ = testcontainers.TerminateContainer(redisContainer)
	})

	endpoint, err := redisContainer.Endpoint(ctx, "")
	if err != nil {
		t.Fatalf("Ошибка получения адреса Redis: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: endpoint})
	t.Cleanup(func() {
		_ = rdb.Close()
	})

	return rdb
}

func strPtr(s string) *string     { return &s }
func intPtr(i int) *int           { return &i }
func floatPtr(f float64) *float64 { return &f }

func TestMovieRepository_Integration(t *testing.T) {
	db := setupPostgres(t)
	repo := repository.NewMovieRepository(db)
	ctx := context.Background()

	_, err := repo.GetLastMovie(ctx)
	if !errors.Is(err, domain.ErrorMoviesNotFound) {
		t.Fatalf("Ожидалась ошибка domain.ErrorMoviesNotFound, получено: %v", err)
	}

	_, err = repo.GetByID(ctx, 1)
	if !errors.Is(err, domain.ErrorMoviesNotFound) {
		t.Fatalf("Ожидалась ошибка domain.ErrorMoviesNotFound, получено: %v", err)
	}

	m1Old := domain.Movie{
		Id:       1,
		Title:    "To Rome with Love",
		Year:     2012,
		Director: "Woody Allen",
	}
	if err := repo.Save(ctx, m1Old); err != nil {
		t.Fatalf("Ошибка сохранения фильма из ДЗ 7: %v", err)
	}

	m1Updated := domain.Movie{
		Id:              1,
		Title:           "To Rome with Love",
		Year:            2012,
		Director:        "Woody Allen",
		Genre:           strPtr("романтическая комедия"),
		DurationMinutes: intPtr(112),
		WikidataID:      strPtr("Q29658"),
		PosterImageURL:  strPtr("https://example.com"),
		Ratings:         floatPtr(7.5),
	}
	if err := repo.Save(ctx, m1Updated); err != nil {
		t.Fatalf("Ошибка обновления дополнительных полей фильма: %v", err)
	}

	got, err := repo.GetByID(ctx, 1)
	if err != nil {
		t.Fatalf("Ошибка получения фильма по ID: %v", err)
	}
	if got.Genre == nil || *got.Genre != "романтическая комедия" {
		t.Errorf("Неверный жанр фильма: %v", got.Genre)
	}
	if got.DurationMinutes == nil || *got.DurationMinutes != 112 {
		t.Errorf("Неверная длительность фильма: %v", got.DurationMinutes)
	}
	if got.Ratings == nil || *got.Ratings != 7.5 {
		t.Errorf("Неверный рейтинг фильма: %v", got.Ratings)
	}

	m2 := domain.Movie{
		Id:       2,
		Title:    "Solaris",
		Year:     1972,
		Director: "Andrei Tarkovsky",
	}
	if err := repo.Save(ctx, m2); err != nil {
		t.Fatalf("Ошибка сохранения второго фильма: %v", err)
	}

	last, err := repo.GetLastMovie(ctx)
	if err != nil || last.Id != 2 {
		t.Fatalf("Ожидался последний фильм с id=2, получено: %+v, ошибка: %v", last, err)
	}

	all, err := repo.GetAll(ctx)
	if err != nil || len(all) != 2 {
		t.Fatalf("Ожидалось 2 фильма, получено: %d, ошибка: %v", len(all), err)
	}

	emptySlice, err := repo.GetByIDs(ctx, []int{})
	if err != nil || len(emptySlice) != 0 {
		t.Fatalf("Ожидался пустой список, получено: %v, ошибка: %v", emptySlice, err)
	}

	byIDs, err := repo.GetByIDs(ctx, []int{1, 2})
	if err != nil || len(byIDs) != 2 {
		t.Fatalf("Ожидалось 2 фильма по списку ID, получено: %d, ошибка: %v", len(byIDs), err)
	}
}

func TestRedisRepository_Integration(t *testing.T) {
	rdb := setupRedis(t)
	repo := repository.NewRedisRepository(rdb)
	ctx := context.Background()

	movies := []domain.Movie{
		{Id: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"},
		{Id: 2, Title: "Stalker", Year: 1979, Director: "Andrei Tarkovsky"},
		{Id: 3, Title: "To Rome with Love", Year: 2012, Director: "Woody Allen"},
	}

	if err := repo.RebuildIndex(ctx, movies); err != nil {
		t.Fatalf("Ошибка построения индекса Redis: %v", err)
	}

	ids, err := repo.SearchIDs(ctx, "Tarkovsky")
	if err != nil {
		t.Fatalf("Ошибка поиска по режиссёру: %v", err)
	}
	sort.Ints(ids)
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Fatalf("Ожидались ID [1 2], получено: %v", ids)
	}

	idsSingle, err := repo.SearchIDs(ctx, "Solaris Tarkovsky")
	if err != nil || len(idsSingle) != 1 || idsSingle[0] != 1 {
		t.Fatalf("Ожидался ID, получено: %v, ошибка: %v", idsSingle, err)
	}

	_, found, err := repo.GetCachedSearch(ctx, "solaris")
	if err != nil || found {
		t.Fatalf("Ожидался промах кэша, found=%v, ошибка: %v", found, err)
	}

	if err := repo.SetCachedSearch(ctx, "solaris", movies[:1]); err != nil {
		t.Fatalf("Ошибка сохранения результата поиска в кэш: %v", err)
	}

	cached, found, err := repo.GetCachedSearch(ctx, "solaris")
	if err != nil || !found || len(cached) != 1 || cached[0].Title != "Solaris" {
		t.Fatalf("Ожидался фильм Solaris из кэша, получено: %+v, found=%v, ошибка: %v", cached, found, err)
	}

	if err := repo.RebuildIndex(ctx, nil); err != nil {
		t.Fatalf("Ошибка очистки индекса Redis: %v", err)
	}
	_, foundAfterRebuild, _ := repo.GetCachedSearch(ctx, "solaris")
	if foundAfterRebuild {
		t.Fatalf("Ожидалась очистка кэша после перестроения индекса")
	}
}
