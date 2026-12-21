package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Matvei-Babushkin/task-6/internal/db"
)

const (
	namesQuery       = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
	nameColumn       = "name"
)

var (
	errQuery = errors.New("query failed")
	errRead  = errors.New("row reading failed")
)

type nameCase struct {
	name      string
	rows      *sqlmock.Rows
	queryErr  error
	want      []string
	wantErr   error
	errPrefix string
}

func makeRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{nameColumn})

	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}

func nameCases(names []string) []nameCase {
	return []nameCase{
		{
			name: "success",
			rows: makeRows(names),
			want: names,
		},
		{
			name: "empty result",
			rows: makeRows(nil),
		},
		{
			name:      "query error",
			queryErr:  errQuery,
			wantErr:   errQuery,
			errPrefix: "db query:",
		},
		{
			name:      "scan error",
			rows:      makeRows([]string{"Pavel"}).AddRow(nil),
			errPrefix: "rows scanning:",
		},
		{
			name:      "iteration error",
			rows:      makeRows([]string{"Pavel", "Olga"}).RowError(1, errRead),
			wantErr:   errRead,
			errPrefix: "rows error:",
		},
	}
}

func createMockDB(t *testing.T) (db.DBService, sqlmock.Sqlmock) {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn), mock
}

func expectQuery(mock sqlmock.Sqlmock, query string, tc nameCase) {
	expected := mock.ExpectQuery(query)

	if tc.queryErr != nil {
		expected.WillReturnError(tc.queryErr)

		return
	}

	expected.WillReturnRows(tc.rows).RowsWillBeClosed()
}

func checkNames(t *testing.T, tc nameCase, names []string, err error) {
	t.Helper()

	if tc.errPrefix != "" {
		require.ErrorContains(t, err, tc.errPrefix)
		require.Nil(t, names)

		if tc.wantErr != nil {
			require.ErrorIs(t, err, tc.wantErr)
		}

		return
	}

	require.NoError(t, err)
	require.Equal(t, tc.want, names)
}

func testNames(
	t *testing.T,
	query string,
	method func(db.DBService) ([]string, error),
	names []string,
) {
	t.Helper()

	for _, tc := range nameCases(names) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service, mock := createMockDB(t)
			expectQuery(mock, query, tc)

			result, err := method(service)
			checkNames(t, tc, result, err)

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, namesQuery, db.DBService.GetNames, []string{"Anna", "Pavel", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, uniqueNamesQuery, db.DBService.GetUniqueNames, []string{"Anna", "Pavel"})
}
