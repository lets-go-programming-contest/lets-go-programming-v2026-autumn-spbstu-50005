package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/xayse/task-6/internal/db"
)

const nameColumn = "name"

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		wantErr     error
		queryErr    error
		wantErrText string
		rows        func() *sqlmock.Rows
		want        []string
	}{
		{
			name: "success",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn}).
					AddRow("Alice").
					AddRow("Bob")
			},
			want: []string{"Alice", "Bob"},
		},
		{
			name: "empty result",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn})
			},
			want: nil,
		},
		{
			name:        "query error",
			queryErr:    sql.ErrConnDone,
			wantErr:     sql.ErrConnDone,
			wantErrText: "db query",
		},
		{
			name: "scan error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
			},
			wantErrText: "rows scanning",
		},
		{
			name: "rows iteration error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn}).
					AddRow("Charlie").
					AddRow("Dave").
					RowError(1, sql.ErrTxDone)
			},
			wantErr:     sql.ErrTxDone,
			wantErrText: "rows error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			expect := mock.ExpectQuery("SELECT name FROM users")

			if tc.queryErr != nil {
				expect.WillReturnError(tc.queryErr)
			} else {
				expect.WillReturnRows(tc.rows())
			}

			service := db.New(mockDB)
			got, err := service.GetNames()

			if tc.wantErrText != "" {
				require.ErrorContains(t, err, tc.wantErrText)

				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}

				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		wantErr     error
		queryErr    error
		wantErrText string
		rows        func() *sqlmock.Rows
		want        []string
	}{
		{
			name: "success",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn}).
					AddRow("Ivan").
					AddRow("Petr")
			},
			want: []string{"Ivan", "Petr"},
		},
		{
			name: "empty result",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn})
			},
			want: nil,
		},
		{
			name:        "query error",
			queryErr:    sql.ErrConnDone,
			wantErr:     sql.ErrConnDone,
			wantErrText: "db query",
		},
		{
			name: "scan error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
			},
			wantErrText: "rows scanning",
		},
		{
			name: "rows iteration error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{nameColumn}).
					AddRow("Oleg").
					AddRow("Max").
					RowError(1, sql.ErrTxDone)
			},
			wantErr:     sql.ErrTxDone,
			wantErrText: "rows error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			expect := mock.ExpectQuery("SELECT DISTINCT name FROM users")

			if tc.queryErr != nil {
				expect.WillReturnError(tc.queryErr)
			} else {
				expect.WillReturnRows(tc.rows())
			}

			service := db.New(mockDB)
			got, err := service.GetUniqueNames()

			if tc.wantErrText != "" {
				require.ErrorContains(t, err, tc.wantErrText)

				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}

				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
