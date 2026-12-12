package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/estoiko/task-6/internal/db"
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()
	testNamesQuery(t, "SELECT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()
	testNamesQuery(t, "SELECT DISTINCT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func testNamesQuery(t *testing.T, statement string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	queryErr := sql.ErrConnDone
	rowErr := io.ErrUnexpectedEOF
	cases := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		want        []string
		wantErr     error
		wantContext string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Egor").AddRow("Gabriel"),
			want: []string{"Ivan", "Egor", "Gabriel"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
		{
			name:        "query error",
			queryErr:    queryErr,
			wantErr:     queryErr,
			wantContext: "db query",
		},
		{
			name:        "scan error",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantContext: "rows scanning",
		},
		{
			name:        "row iteration error",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Linus").RowError(1, rowErr),
			wantErr:     rowErr,
			wantContext: "rows error",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			t.Cleanup(func() {
				require.NoError(t, database.Close())
				require.NoError(t, mock.ExpectationsWereMet())
			})

			expectedQuery := mock.ExpectQuery(statement)
			if testCase.queryErr != nil {
				expectedQuery.WillReturnError(testCase.queryErr)
			} else {
				expectedQuery.WillReturnRows(testCase.rows).RowsWillBeClosed()
			}

			mock.ExpectClose()

			got, err := call(db.New(database))
			require.Equal(t, testCase.want, got)

			switch {
			case testCase.wantErr != nil:
				require.ErrorIs(t, err, testCase.wantErr)
			case testCase.wantContext == "":
				require.NoError(t, err)
			default:
				require.Error(t, err)
			}

			if testCase.wantContext != "" {
				require.ErrorContains(t, err, testCase.wantContext)
			}
		})
	}
}
