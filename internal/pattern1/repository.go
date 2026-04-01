package pattern1

import (
	"context"
	"database/sql"
	"errors"
)

var ErrDepthLimitExceeded = errors.New("これ以上深い階層は作成できません")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, parentID sql.NullInt64, title string) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if parentID.Valid {
		// 親行をロックし、同時実行時のすり抜けを抑止する
		var parentsParentID sql.NullInt64
		err := tx.QueryRowContext(ctx,
			"SELECT parent_id FROM tasks_p1 WHERE id = ? FOR UPDATE",
			parentID.Int64,
		).Scan(&parentsParentID)
		if err != nil {
			return 0, err
		}
		if parentsParentID.Valid {
			return 0, ErrDepthLimitExceeded
		}
	}

	result, err := tx.ExecContext(
		ctx,
		"INSERT INTO tasks_p1 (parent_id, title) VALUES (?, ?)",
		nullableInt64Arg(parentID),
		title,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return id, nil
}

func nullableInt64Arg(v sql.NullInt64) any {
	if v.Valid {
		return v.Int64
	}
	return nil
}
