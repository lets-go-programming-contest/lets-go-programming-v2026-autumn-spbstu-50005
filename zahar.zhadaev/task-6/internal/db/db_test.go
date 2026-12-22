package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	dbpkg "task-6/internal/db"
)

var errStub = errors.New("stub error")

type queryFn func(dbpkg.DBService) ([]string, error)

type dbCase struct {
	title     string
	exec      queryFn
	statement string
	makeRows  func() *sqlmock.Rows
	returnErr error
	want      []string
	wantText  string
}

func TestDBServiceMatrix(t *testing.T) {
	t.Parallel()

	cases := []dbCase{
		{
			title:     "GetNames ok",
			exec:      dbpkg.DBService.GetNames,
			statement: "SELECT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Alexandr").
					AddRow("Vladimir")
			},
			want: []string{"Alexandr", "Vladimir"},
		},
		{
			title:     "GetNames empty",
			exec:      dbpkg.DBService.GetNames,
			statement: "SELECT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
			want: nil,
		},
		{
			title:     "GetNames query err",
			exec:      dbpkg.DBService.GetNames,
			statement: "SELECT name FROM users",
			returnErr: errStub,
			wantText:  "db query",
		},
		{
			title:     "GetNames scan err",
			exec:      dbpkg.DBService.GetNames,
			statement: "SELECT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			wantText: "rows scanning",
		},
		{
			title:     "GetNames iteration err",
			exec:      dbpkg.DBService.GetNames,
			statement: "SELECT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Alexandr").
					AddRow("Vladimir").
					RowError(1, errStub)
			},
			wantText: "rows error",
		},
		{
			title:     "GetUniqueNames ok",
			exec:      dbpkg.DBService.GetUniqueNames,
			statement: "SELECT DISTINCT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Alexandr").
					AddRow("Vladimir")
			},
			want: []string{"Alexandr", "Vladimir"},
		},
		{
			title:     "GetUniqueNames empty",
			exec:      dbpkg.DBService.GetUniqueNames,
			statement: "SELECT DISTINCT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
			want: nil,
		},
		{
			title:     "GetUniqueNames query err",
			exec:      dbpkg.DBService.GetUniqueNames,
			statement: "SELECT DISTINCT name FROM users",
			returnErr: errStub,
			wantText:  "db query",
		},
		{
			title:     "GetUniqueNames scan err",
			exec:      dbpkg.DBService.GetUniqueNames,
			statement: "SELECT DISTINCT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			wantText: "rows scanning",
		},
		{
			title:     "GetUniqueNames iteration err",
			exec:      dbpkg.DBService.GetUniqueNames,
			statement: "SELECT DISTINCT name FROM users",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Alexandr").
					AddRow("Vladimir").
					RowError(1, errStub)
			},
			wantText: "rows error",
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(
				sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
			)
			require.NoError(t, err)

			t.Cleanup(func() {
				require.NoError(t, mock.ExpectationsWereMet())
			})

			expect := mock.ExpectQuery(tc.statement)
			if tc.returnErr != nil {
				expect.WillReturnError(tc.returnErr)
			} else {
				expect.WillReturnRows(tc.makeRows())
			}

			service := dbpkg.New(conn)

			got, err := tc.exec(service)

			if tc.wantText != "" {
				require.ErrorContains(t, err, tc.wantText)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}
