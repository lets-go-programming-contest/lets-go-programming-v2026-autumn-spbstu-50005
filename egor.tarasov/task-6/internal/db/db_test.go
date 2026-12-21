package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/tarasovea/task-6/internal/db"
)

var errExpected = errors.New("expected error")

type namesFunc func(db.DBService) ([]string, error)

func TestDBService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		call      namesFunc
		query     string
		setupRows func() *sqlmock.Rows
		setupErr  error
		want      []string
		wantErr   string
	}{
		{
			name:  "GetNames success",
			call:  db.DBService.GetNames,
			query: "SELECT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Alexandr").AddRow("Vladimir")
			},
			want: []string{"Alexandr", "Vladimir"},
		},
		{
			name:  "GetNames empty result",
			call:  db.DBService.GetNames,
			query: "SELECT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
			want: nil,
		},
		{
			name:     "GetNames query error",
			call:     db.DBService.GetNames,
			query:    "SELECT name FROM users",
			setupErr: errExpected,
			wantErr:  "db query",
		},
		{
			name:  "GetNames scan error",
			call:  db.DBService.GetNames,
			query: "SELECT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			wantErr: "rows scanning",
		},
		{
			name:  "GetNames rows error",
			call:  db.DBService.GetNames,
			query: "SELECT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Alexandr").
					AddRow("Vladimir").
					RowError(1, errExpected)
			},
			wantErr: "rows error",
		},
		{
			name:  "GetUniqueNames success",
			call:  db.DBService.GetUniqueNames,
			query: "SELECT DISTINCT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Alexandr").AddRow("Vladimir")
			},
			want: []string{"Alexandr", "Vladimir"},
		},
		{
			name:  "GetUniqueNames empty result",
			call:  db.DBService.GetUniqueNames,
			query: "SELECT DISTINCT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
			want: nil,
		},
		{
			name:     "GetUniqueNames query error",
			call:     db.DBService.GetUniqueNames,
			query:    "SELECT DISTINCT name FROM users",
			setupErr: errExpected,
			wantErr:  "db query",
		},
		{
			name:  "GetUniqueNames scan error",
			call:  db.DBService.GetUniqueNames,
			query: "SELECT DISTINCT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			wantErr: "rows scanning",
		},
		{
			name:  "GetUniqueNames rows error",
			call:  db.DBService.GetUniqueNames,
			query: "SELECT DISTINCT name FROM users",
			setupRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Alexandr").
					AddRow("Vladimir").
					RowError(1, errExpected)
			},
			wantErr: "rows error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			defer sqlDB.Close()

			expectation := mock.ExpectQuery(tt.query)
			if tt.setupErr != nil {
				expectation.WillReturnError(tt.setupErr)
			} else {
				expectation.WillReturnRows(tt.setupRows())
			}

			service := db.New(sqlDB)

			got, err := tt.call(service)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
