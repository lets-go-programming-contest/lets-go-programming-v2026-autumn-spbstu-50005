package db_test

import (
	"errors"
	"testing"

	"github.com/AlEx-Truno/task-6/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows iteration failed")
)

type namesCase struct {
	name     string
	rows     func() *sqlmock.Rows
	queryErr error
	want     []string
	wantErr  string
}

func namesCases() []namesCase {
	return []namesCase{
		{
			name: "success",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob")
			},
			want: []string{"Alice", "Bob"},
		},
		{
			name: "empty result",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
		},
		{
			name:     "query error",
			queryErr: errQuery,
			wantErr:  "db query",
		},
		{
			name: "scan error on null",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			wantErr: "rows scanning",
		},
		{
			name: "rows iteration error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Alice").RowError(0, errRows)
			},
			wantErr: "rows error",
		},
	}
}

func runNamesCases(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, tc := range namesCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			t.Cleanup(func() { _ = sqlDB.Close() })

			expectation := mock.ExpectQuery(query)
			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(tc.rows())
			}

			names, err := call(db.New(sqlDB))

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, names)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runNamesCases(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runNamesCases(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
