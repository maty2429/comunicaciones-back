package repository_test

import (
	"context"
	"errors"
	"testing"

	"comunicaciones/internal/modules/category/domain"
	"comunicaciones/internal/modules/category/repository"
	"comunicaciones/internal/shared/apperror"
	"comunicaciones/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

type fakeRow struct {
	err error
}

func (r fakeRow) Scan(...any) error {
	return r.err
}

type fakeDBTX struct {
	execFn     func(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	queryFn    func(context.Context, string, ...interface{}) (pgx.Rows, error)
	queryRowFn func(context.Context, string, ...interface{}) pgx.Row
}

func (db *fakeDBTX) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	if db.execFn != nil {
		return db.execFn(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (db *fakeDBTX) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	if db.queryFn != nil {
		return db.queryFn(ctx, sql, args...)
	}
	return nil, errors.New("unexpected query")
}

func (db *fakeDBTX) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	if db.queryRowFn != nil {
		return db.queryRowFn(ctx, sql, args...)
	}
	return fakeRow{err: errors.New("unexpected query row")}
}

func TestUpdate_MapsNoRowsToNotFoundAndTouchesUpdatedAt(t *testing.T) {
	var query string
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, sql string, _ ...interface{}) pgx.Row {
			query = sql
			return fakeRow{err: pgx.ErrNoRows}
		},
	}
	repo := repository.New(store.New(db))

	_, err := repo.Update(context.Background(), &domain.Category{
		ID:     uuid.New(),
		Name:   "General",
		Module: domain.ModuleNews,
	})

	assert.ErrorIs(t, err, apperror.ErrNotFound)
	assert.Contains(t, query, "updated_at = NOW()")
}
