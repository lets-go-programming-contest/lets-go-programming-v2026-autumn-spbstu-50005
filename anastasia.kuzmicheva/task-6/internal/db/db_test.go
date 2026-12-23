package db_test

import (
	"database/sql"
	"errors"
	"task-6/internal/db"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var errRowsBroken = errors.New("rows iteration broken")

func TestDBService(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		exec  func(db.DBService) ([]string, error)
	}{
		{
			name:  "GetNames",
			query: "SELECT name FROM users",
			exec:  db.DBService.GetNames,
		},
		{
			name:  "GetUniqueNames",
			query: "SELECT DISTINCT name FROM users",
			exec:  db.DBService.GetUniqueNames,
		},
	}

	for _, m := range methods {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			checkMethod(t, m.query, m.exec)
		})
	}
}

func checkMethod(t *testing.T, query string, exec func(db.DBService) ([]string, error)) {
	t.Helper()

	cases := []struct {
		label     string
		mockSetup func(*sqlmock.ExpectedQuery)
		want      []string
		wantErr   string
		targetErr error
	}{
		{
			label: "success",
			mockSetup: func(exp *sqlmock.ExpectedQuery) {
				exp.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Ivan"))
			},
			want: []string{"Anna", "Ivan"},
		},
		{
			label: "empty",
			mockSetup: func(exp *sqlmock.ExpectedQuery) {
				exp.WillReturnRows(sqlmock.NewRows([]string{"name"}))
			},
		},
		{
			label: "query error",
			mockSetup: func(exp *sqlmock.ExpectedQuery) {
				exp.WillReturnError(sql.ErrConnDone)
			},
			wantErr:   "select names",
			targetErr: sql.ErrConnDone,
		},
		{
			label: "scan error",
			mockSetup: func(exp *sqlmock.ExpectedQuery) {
				exp.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
			},
			wantErr: "scan name",
		},
		{
			label: "rows error",
			mockSetup: func(exp *sqlmock.ExpectedQuery) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").RowError(0, errRowsBroken)
				exp.WillReturnRows(rows)
			},
			wantErr:   "iterate rows",
			targetErr: errRowsBroken,
		},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			t.Cleanup(func() { _ = conn.Close() })

			tc.mockSetup(mock.ExpectQuery(query).WithoutArgs())

			got, err := exec(db.New(conn))

			require.NoError(t, mock.ExpectationsWereMet())

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, got)

				if tc.targetErr != nil {
					require.ErrorIs(t, err, tc.targetErr)
				}

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
