package repository

import (
	"context"
	"encoding/json"
	"errors"
	"go-courses/domain"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/redis/go-redis/v9"
)

const (
	indexPrefix = "idx:word:"
	cachePrefix = "cache:search:"
	cacheTTL    = 3600 * time.Second
)

type RedisRepository struct {
	client *redis.Client
}

func NewRedisRepository(client *redis.Client) *RedisRepository {
	return &RedisRepository{client: client}
}

func Tokenize(text string) []string {
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})

	unique := make(map[string]struct{}, len(words))
	result := make([]string, 0, len(words))
	for _, w := range words {
		lower := strings.ToLower(w)
		if lower != "" {
			if _, exists := unique[lower]; !exists {
				unique[lower] = struct{}{}
				result = append(result, lower)
			}
		}
	}
	return result
}

func (r *RedisRepository) RebuildIndex(ctx context.Context, movies []domain.Movie) error {
	patterns := []string{indexPrefix + "*", cachePrefix + "*"}
	for _, pattern := range patterns {
		iter := r.client.Scan(ctx, 0, pattern, 0).Iterator()
		var keysToDelete []string
		for iter.Next(ctx) {
			keysToDelete = append(keysToDelete, iter.Val())
		}
		if err := iter.Err(); err != nil {
			return err
		}
		if len(keysToDelete) > 0 {
			if err := r.client.Del(ctx, keysToDelete...).Err(); err != nil {
				return err
			}
		}
	}

	if len(movies) == 0 {
		return nil
	}

	pipe := r.client.Pipeline()
	for _, m := range movies {
		tokens := Tokenize(m.Title + " " + m.Director)
		for _, token := range tokens {
			pipe.SAdd(ctx, indexPrefix+token, m.Id)
		}
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisRepository) SearchIDs(ctx context.Context, query string) ([]int, error) {
	tokens := Tokenize(query)
	if len(tokens) == 0 {
		return []int{}, nil
	}

	keys := make([]string, len(tokens))
	for i, t := range tokens {
		keys[i] = indexPrefix + t
	}

	rawIDs, err := r.client.SInter(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	ids := make([]int, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id, err := strconv.Atoi(raw)
		if err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (r *RedisRepository) GetCachedSearch(ctx context.Context, query string) ([]domain.Movie, bool, error) {
	data, err := r.client.Get(ctx, cachePrefix+query).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var movies []domain.Movie
	if err := json.Unmarshal(data, &movies); err != nil {
		return nil, false, err
	}
	if movies == nil {
		movies = []domain.Movie{}
	}
	return movies, true, nil
}

func (r *RedisRepository) SetCachedSearch(ctx context.Context, query string, movies []domain.Movie) error {
	if movies == nil {
		movies = []domain.Movie{}
	}
	data, err := json.Marshal(movies)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, cachePrefix+query, data, cacheTTL).Err()
}
