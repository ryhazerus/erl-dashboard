package main

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
	_ "modernc.org/sqlite"
)

// CounterRow represents a single rate limit counter entry.
type CounterRow struct {
	Key           string
	Count         int64
	BucketKey     string
	WindowSeconds int64 // -1 when unavailable (e.g. Redis)
}

// CounterReader is the interface both SQLite and Redis readers implement.
type CounterReader interface {
	ReadCounters() ([]CounterRow, error)
	Close() error
}

// ---------------------------------------------------------------------------
// SQLite reader
// ---------------------------------------------------------------------------

// SQLiteReader reads rate limit counters from a shared SQLite database.
type SQLiteReader struct {
	db *sql.DB
}

// NewSQLiteReader opens the SQLite database at the given path in read-only mode.
func NewSQLiteReader(path string) (*SQLiteReader, error) {
	dsn := fmt.Sprintf("file:%s?mode=ro", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("erl-dashboard: open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("erl-dashboard: ping db: %w", err)
	}
	return &SQLiteReader{db: db}, nil
}

// ReadCounters returns all rows from the erl_counters table.
func (r *SQLiteReader) ReadCounters() ([]CounterRow, error) {
	rows, err := r.db.Query(
		`SELECT key, count, bucket_key, window_seconds FROM erl_counters ORDER BY key`,
	)
	if err != nil {
		return nil, fmt.Errorf("erl-dashboard: query: %w", err)
	}
	defer rows.Close()

	var result []CounterRow
	for rows.Next() {
		var c CounterRow
		if err := rows.Scan(&c.Key, &c.Count, &c.BucketKey, &c.WindowSeconds); err != nil {
			return nil, fmt.Errorf("erl-dashboard: scan: %w", err)
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

// Close closes the database connection.
func (r *SQLiteReader) Close() error {
	return r.db.Close()
}

// ---------------------------------------------------------------------------
// Redis reader
// ---------------------------------------------------------------------------

// RedisReader reads rate limit counters from Redis by scanning for erl:* keys.
type RedisReader struct {
	client *redis.Client
}

// NewRedisReader connects to Redis at the given address (host:port).
func NewRedisReader(addr string) (*RedisReader, error) {
	client := redis.NewClient(&redis.Options{Addr: addr})
	if err := client.Ping(context.Background()).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("erl-dashboard: redis ping: %w", err)
	}
	return &RedisReader{client: client}, nil
}

// ReadCounters scans all erl:* hash keys and returns their counter data.
func (r *RedisReader) ReadCounters() ([]CounterRow, error) {
	ctx := context.Background()
	var result []CounterRow
	var cursor uint64

	for {
		keys, next, err := r.client.Scan(ctx, cursor, "erl:*", 100).Result()
		if err != nil {
			return nil, fmt.Errorf("erl-dashboard: redis scan: %w", err)
		}

		for _, key := range keys {
			vals, err := r.client.HGetAll(ctx, key).Result()
			if err != nil {
				return nil, fmt.Errorf("erl-dashboard: redis hgetall %s: %w", key, err)
			}
			if len(vals) == 0 {
				continue
			}

			count, _ := strconv.ParseInt(vals["count"], 10, 64)
			result = append(result, CounterRow{
				Key:           strings.TrimPrefix(key, "erl:"),
				Count:         count,
				BucketKey:     vals["bucket_key"],
				WindowSeconds: -1, // not stored in Redis
			})
		}

		cursor = next
		if cursor == 0 {
			break
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Key < result[j].Key
	})
	return result, nil
}

// Close closes the Redis client.
func (r *RedisReader) Close() error {
	return r.client.Close()
}
