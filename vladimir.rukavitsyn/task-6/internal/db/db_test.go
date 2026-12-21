package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/RukavitsynVladimir/task-6/internal/db"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowBroken   = errors.New("row is broken")
)

type scenario struct {
	title      string
	buildRows  func() *sqlmock.Rows
	queryError error
	expected   []string
	errorText  string
}

func scenarios() []scenario {
	return []scenario{
		{
			title: "returns all rows",
			buildRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Boris")
			},
			expected: []string{"Anna", "Boris"},
		},
		{
			title: "no rows",
			buildRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
		},
		{
			title:      "database returns error",
			queryError: errQueryFailed,
			errorText:  "db query",
		},
		{
			title: "null cannot be scanned",
			buildRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			errorText: "rows scanning",
		},
		{
			title: "error while iterating",
			buildRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Anna").RowError(0, errRowBroken)
			},
			errorText: "rows error",
		},
	}
}

func checkMethod(t *testing.T, sqlText string, method func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, item := range scenarios() {
		t.Run(item.title, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() { _ = conn.Close() })

			query := mock.ExpectQuery(sqlText)
			if item.queryError != nil {
				query.WillReturnError(item.queryError)
			} else {
				query.WillReturnRows(item.buildRows())
			}

			result, err := method(db.New(conn))

			if item.errorText != "" {
				require.ErrorContains(t, err, item.errorText)
				require.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.Equal(t, item.expected, result)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	checkMethod(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	checkMethod(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
