package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"employee-import/db/sqlc-gen"
)

const (
	CacheTTL    = 5 * time.Minute
	listKey     = "employees:list"
	employeeKey = "employee:%d"
)

func ConnectRedis(addr string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return client, nil
}

func GetCachedList(ctx context.Context, client *redis.Client) ([]sqlcgen.Employee, error) {
	data, err := client.Get(ctx, listKey).Bytes()
	if err != nil {
		return nil, err
	}
	var employees []sqlcgen.Employee
	return employees, json.Unmarshal(data, &employees)
}

func SetCachedList(ctx context.Context, client *redis.Client, employees []sqlcgen.Employee) error {
	data, err := json.Marshal(employees)
	if err != nil {
		return err
	}
	return client.Set(ctx, listKey, data, CacheTTL).Err()
}

func InvalidateList(ctx context.Context, client *redis.Client) error {
	return client.Del(ctx, listKey).Err()
}

func GetCachedEmployee(ctx context.Context, client *redis.Client, id int64) (*sqlcgen.Employee, error) {
	data, err := client.Get(ctx, fmt.Sprintf(employeeKey, id)).Bytes()
	if err != nil {
		return nil, err
	}
	var e sqlcgen.Employee
	return &e, json.Unmarshal(data, &e)
}

func SetCachedEmployee(ctx context.Context, client *redis.Client, e *sqlcgen.Employee) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return client.Set(ctx, fmt.Sprintf(employeeKey, e.ID), data, CacheTTL).Err()
}

func InvalidateEmployee(ctx context.Context, client *redis.Client, id int64) error {
	return client.Del(ctx, fmt.Sprintf(employeeKey, id)).Err()
}
