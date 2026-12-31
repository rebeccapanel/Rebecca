package nodecontroller

import (
	"context"
	"database/sql"

	"github.com/rebeccapanel/rebecca/internal/app/freeze"
)

func applyFreeze[T any](ctx context.Context, db *sql.DB, users []T, userID func(*T) int64, expire func(*T) **int64) ([]T, error) {
	state, err := freeze.Load(ctx, db)
	if err != nil || !state.Active() || len(users) == 0 {
		return users, err
	}
	ids := make([]int64, len(users))
	for i := range users {
		ids[i] = userID(&users[i])
	}
	services := make(map[int64]*int64, len(ids))
	err = forEachInt64Chunk(ids, usagePersistBatchSize, func(chunk []int64) error {
		rows, err := db.QueryContext(ctx, `SELECT id, service_id FROM users WHERE id IN (`+placeholders(len(chunk))+`)`, int64Args(chunk)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var service sql.NullInt64
			if err := rows.Scan(&id, &service); err != nil {
				return err
			}
			if service.Valid {
				services[id] = &service.Int64
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	result := users[:0]
	for i := range users {
		user := users[i]
		service := services[userID(&user)]
		if state.Full(service) {
			continue
		}
		if expire != nil {
			if value := *expire(&user); value != nil && *value > state.Cutoff(service, *value) {
				*expire(&user) = nil
			}
		}
		result = append(result, user)
	}
	return result, nil
}
