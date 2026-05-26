package repository_test

import (
	"context"
	"errors"
	"testing"

	"comunicaciones/internal/modules/user/domain"
	"comunicaciones/internal/modules/user/repository"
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

func TestSave_MapsUniqueViolationToConflict(t *testing.T) {
	db := &fakeDBTX{
		queryRowFn: func(context.Context, string, ...interface{}) pgx.Row {
			return fakeRow{err: &pgconn.PgError{Code: "23505"}}
		},
	}
	repo := repository.New(store.New(db))

	_, err := repo.Save(context.Background(), &domain.User{
		RUT:          "12345678-5",
		Email:        "ana@example.com",
		PasswordHash: "hash",
		FirstName:    "Ana",
		LastName:     "González",
	})

	assert.ErrorIs(t, err, apperror.ErrConflict)
}

func TestUpdate_MapsNoRowsToNotFound(t *testing.T) {
	db := &fakeDBTX{
		queryRowFn: func(context.Context, string, ...interface{}) pgx.Row {
			return fakeRow{err: pgx.ErrNoRows}
		},
	}
	repo := repository.New(store.New(db))

	_, err := repo.Update(context.Background(), &domain.User{
		ID:        uuid.New(),
		FirstName: "Ana",
		LastName:  "González",
		IsActive:  true,
	})

	assert.ErrorIs(t, err, apperror.ErrNotFound)
}
