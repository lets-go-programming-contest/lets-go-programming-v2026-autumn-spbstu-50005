package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/sbalyk/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

func newService(t *testing.T, query string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()

	database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	expected := mock.ExpectQuery(query).WithoutArgs()
	mock.ExpectClose()

	t.Cleanup(func() {
		require.NoError(t, database.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(database), expected
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT name FROM users"

	service, expected := newService(t, query)
	rows := sqlmock.NewRows([]string{"name"}).AddRow("Лена").AddRow("Миша").AddRow("Лена")
	expected.WillReturnRows(rows).RowsWillBeClosed()

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"Лена", "Миша", "Лена"}, names)

	checkOtherCases(t, query, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT DISTINCT name FROM users"

	service, expected := newService(t, query)
	rows := sqlmock.NewRows([]string{"name"}).AddRow("Лена").AddRow("Миша")
	expected.WillReturnRows(rows).RowsWillBeClosed()

	names, err := service.GetUniqueNames()
	require.NoError(t, err)
	require.Equal(t, []string{"Лена", "Миша"}, names)

	checkOtherCases(t, query, db.DBService.GetUniqueNames)
}

func checkOtherCases(t *testing.T, query string, getNames func(db.DBService) ([]string, error)) {
	t.Helper()

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		expected.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

		names, err := getNames(service)
		require.NoError(t, err)
		require.Nil(t, names)
	})

	t.Run("query failed", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		expected.WillReturnError(sql.ErrConnDone)

		names, err := getNames(service)
		require.ErrorIs(t, err, sql.ErrConnDone)
		require.ErrorContains(t, err, "db query")
		require.Nil(t, names)
	})

	t.Run("null name", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Миша").AddRow(nil)
		expected.WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, names)
	})

	t.Run("reading interrupted", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Миша").AddRow("Лена")
		rows.RowError(1, io.ErrUnexpectedEOF)
		expected.WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.ErrorContains(t, err, "rows error")
		require.Nil(t, names)
	})
}
