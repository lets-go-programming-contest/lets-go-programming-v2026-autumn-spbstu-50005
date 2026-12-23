package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/EfimovDD06/task-6/internal/db"
)

var errIterate = errors.New("iterate failure")

type scenario struct {
	title     string
	rows      *sqlmock.Rows
	queryErr  error
	expected  []string
	errText   string
	errTarget error
}

func runScenarios(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	scenarios := []scenario{
		{
			title:    "normal",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow("Katya").AddRow("Dmitry"),
			expected: []string{"Katya", "Dmitry"},
		},
		{
			title:    "zero rows",
			rows:     sqlmock.NewRows([]string{"name"}),
			expected: nil,
		},
		{
			title:     "driver failed",
			queryErr:  sql.ErrConnDone,
			errText:   "select names",
			errTarget: sql.ErrConnDone,
		},
		{
			title:   "null column",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			errText: "scan name",
		},
		{
			title:     "iteration failed",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow("Katya").AddRow("Dmitry").RowError(1, errIterate),
			errText:   "iterate rows",
			errTarget: errIterate,
		},
	}

	for _, item := range scenarios {
		t.Run(item.title, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() { _ = conn.Close() })

			expectation := mock.ExpectQuery(query)
			if item.queryErr != nil {
				expectation.WillReturnError(item.queryErr)
			} else {
				expectation.WillReturnRows(item.rows)
			}

			result, err := call(db.New(conn))

			if item.errText != "" {
				require.ErrorContains(t, err, item.errText)
				require.Nil(t, result)

				if item.errTarget != nil {
					require.ErrorIs(t, err, item.errTarget)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, item.expected, result)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestServiceNames(t *testing.T) {
	t.Parallel()

	runScenarios(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestServiceUniqueNames(t *testing.T) {
	t.Parallel()

	runScenarios(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
