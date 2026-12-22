package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/murderggg/task-6/internal/db"
)

var errDatabaseUnavailable = errors.New("database unavailable")

func TestDBService(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		run   func(db.DBService) ([]string, error)
	}{
		{"GetNames", "SELECT name FROM users", db.DBService.GetNames},
		{"GetUniqueNames", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			testQueries(t, method.query, method.run)
		})
	}
}

func testQueries(t *testing.T, query string, run func(db.DBService) ([]string, error)) {
	t.Helper()

	cases := []struct {
		name    string
		setup   func(*sqlmock.ExpectedQuery)
		want    []string
		message string
		cause   error
	}{
		{
			name: "records",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Boris")).RowsWillBeClosed()
			},
			want: []string{"Anna", "Boris"},
		},
		{
			name: "empty",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()
			},
		},
		{
			name: "query error",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnError(errDatabaseUnavailable)
			},
			message: "db query:",
			cause:   errDatabaseUnavailable,
		},
		{
			name: "scan error",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil)).RowsWillBeClosed()
			},
			message: "rows scanning:",
		},
		{
			name: "iteration error after first record",
			setup: func(expect *sqlmock.ExpectedQuery) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Boris").RowError(1, errDatabaseUnavailable)
				expect.WillReturnRows(rows).RowsWillBeClosed()
			},
			message: "rows error:",
			cause:   errDatabaseUnavailable,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			defer conn.Close()

			tc.setup(mock.ExpectQuery(query).WithoutArgs())

			got, err := run(db.New(conn))

			require.NoError(t, mock.ExpectationsWereMet())

			if tc.message == "" {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)

				return
			}

			require.Nil(t, got)
			require.ErrorContains(t, err, tc.message)

			if tc.cause != nil {
				require.ErrorIs(t, err, tc.cause)
			}
		})
	}
}
