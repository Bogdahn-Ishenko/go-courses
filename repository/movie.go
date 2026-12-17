package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-courses/domain"
)

type MovieRepository struct {
	db *sql.DB
}

func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{db: db}
}

func (r *MovieRepository) GetByID(ctx context.Context, id int) (domain.Movie, error) {
	var m domain.Movie
	err := r.db.QueryRowContext(ctx, "SELECT id, title, year, director FROM movies WHERE id = $1", id).
		Scan(&m.Id, &m.Title, &m.Year, &m.Director)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Movie{}, domain.ErrorMoviesNotFound
	}
	return m, err
}

func (r *MovieRepository) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	var m domain.Movie
	err := r.db.QueryRowContext(ctx, "SELECT id, title, year, director FROM movies ORDER BY id DESC LIMIT 1").
		Scan(&m.Id, &m.Title, &m.Year, &m.Director)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Movie{}, domain.ErrorMoviesNotFound
	}
	return m, err
}

func (r *MovieRepository) GetExistingIDs(ctx context.Context) (map[int]bool, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id FROM movies")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make(map[int]bool)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = true
	}
	return ids, rows.Err()
}

func (r *MovieRepository) Save(ctx context.Context, m domain.Movie) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO movies (id, title, year, director) VALUES ($1, $2, $3, $4) 
		 ON CONFLICT (id) DO NOTHING`,
		m.Id, m.Title, m.Year, m.Director,
	)
	return err
}

func (r *MovieRepository) GetAll(ctx context.Context) ([]domain.Movie, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, year, director FROM movies")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movies []domain.Movie
	for rows.Next() {
		var m domain.Movie
		if err := rows.Scan(&m.Id, &m.Title, &m.Year, &m.Director); err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}
	return movies, rows.Err()
}

func (r *MovieRepository) GetByIDs(ctx context.Context, ids []int) ([]domain.Movie, error) {
	if len(ids) == 0 {
		return []domain.Movie{}, nil
	}

	rows, err := r.db.QueryContext(ctx, "SELECT id, title, year, director FROM movies WHERE id = ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := make([]domain.Movie, 0, len(ids))
	for rows.Next() {
		var m domain.Movie
		if err := rows.Scan(&m.Id, &m.Title, &m.Year, &m.Director); err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}
	return movies, rows.Err()
}
