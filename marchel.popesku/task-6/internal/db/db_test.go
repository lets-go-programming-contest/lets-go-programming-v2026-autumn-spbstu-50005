package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Haist-PM/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQueryUnavailable = errors.New("query unavailable")
	errRowUnavailable   = errors.New("row unavailable")
)

func TestNameQueries(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		call  func(db.DBService) ([]string, error)
		want  []string
	}{
		{"GetNames", "SELECT name FROM users", db.DBService.GetNames, []string{"Mira", "Denis", "Mira"}},
		{"GetUniqueNames", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Mira", "Denis"}},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()
			checkNameQuery(t, method.query, method.call, method.want)
		})
	}
}

func checkNameQuery(t *testing.T, query string, call func(db.DBService) ([]string, error), wantedNames []string) {
	t.Helper()

	nameColumn := []string{"name"}
	validRows := sqlmock.NewRows(nameColumn)

	for _, name := range wantedNames {
		validRows.AddRow(name)
	}

	cases := []struct {
		name       string
		rows       *sqlmock.Rows
		queryError error
		wantNames  []string
		wantError  error
		message    string
	}{
		{name: "returns names in row order", rows: validRows, wantNames: wantedNames},
		{name: "empty result", rows: sqlmock.NewRows(nameColumn)},
		{name: "query error", queryError: errQueryUnavailable, wantError: errQueryUnavailable, message: "db query:"},
		{
			name:    "null cannot be scanned into string",
			rows:    sqlmock.NewRows(nameColumn).AddRow(nil),
			message: "rows scanning:",
		},
		{
			name:      "error after the first row",
			rows:      sqlmock.NewRows(nameColumn).AddRow("Mira").AddRow("Denis").RowError(1, errRowUnavailable),
			wantError: errRowUnavailable,
			message:   "rows error:",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() {
				conn.Close()
			})

			expectedQuery := mock.ExpectQuery(query).WithoutArgs()
			if tc.queryError != nil {
				expectedQuery.WillReturnError(tc.queryError)
			} else {
				expectedQuery.WillReturnRows(tc.rows).RowsWillBeClosed()
			}

			names, actualError := call(db.New(conn))
			if tc.message == "" {
				require.NoError(t, actualError)
				require.Equal(t, tc.wantNames, names)
			} else {
				require.ErrorContains(t, actualError, tc.message)
				require.Nil(t, names)

				if tc.wantError != nil {
					require.ErrorIs(t, actualError, tc.wantError)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
