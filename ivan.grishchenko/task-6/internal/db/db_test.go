package db_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"task-6/internal/db"
)

var (
	errDBDown   = errors.New("db down")
	errRowRead  = errors.New("row read failed")
	errWrapped  = fmt.Errorf("wrapped: %w", errDBDown)
	errRowWrap  = fmt.Errorf("wrapped: %w", errRowRead)
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob")

		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		svc := db.New(sqlDB)
		got, err := svc.GetNames()

		require.NoError(t, err)
		assert.Equal(t, []string{"Alice", "Bob"}, got)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		mock.ExpectQuery("SELECT name FROM users").WillReturnError(errWrapped)

		svc := db.New(sqlDB)
		got, err := svc.GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "db query:")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		svc := db.New(sqlDB)
		got, err := svc.GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "rows scanning:")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			RowError(0, errRowWrap)

		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		svc := db.New(sqlDB)
		got, err := svc.GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "rows error:")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Charlie")

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		svc := db.New(sqlDB)
		got, err := svc.GetUniqueNames()

		require.NoError(t, err)
		assert.Equal(t, []string{"Alice", "Charlie"}, got)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnError(errWrapped)

		svc := db.New(sqlDB)
		got, err := svc.GetUniqueNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "db query:")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		svc := db.New(sqlDB)
		got, err := svc.GetUniqueNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "rows scanning:")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		defer sqlDB.Close()

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			RowError(0, errRowWrap)

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		svc := db.New(sqlDB)
		got, err := svc.GetUniqueNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "rows error:")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
