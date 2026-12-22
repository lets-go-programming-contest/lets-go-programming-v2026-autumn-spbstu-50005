package db_test

import (
	"errors"
	"testing"

	"task-6/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errExpected = errors.New("expected error")

type testCase struct {
	name     string
	rows     *sqlmock.Rows
	queryErr error
	expected []string
	errText  string
}

func getTestCases() []testCase {
	return []testCase{
		{
			name:     "success",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Petr"),
			expected: []string{"Ivan", "Petr"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:     "query error",
			queryErr: errExpected,
			errText:  "db query",
		},
		{
			name:    "scan error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			errText: "rows scanning",
		},
		{
			name:    "rows error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, errExpected),
			errText: "rows error",
		},
	}
}

func runTests(t *testing.T, query string, method func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, test := range getTestCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() { _ = mockDB.Close() }()

			expectation := mock.ExpectQuery(query)
			if test.queryErr != nil {
				expectation.WillReturnError(test.queryErr)
			} else {
				expectation.WillReturnRows(test.rows)
			}

			names, err := method(db.New(mockDB))

			if test.errText != "" {
				require.ErrorContains(t, err, test.errText)
				assert.Nil(t, names)
			} else {
				require.NoError(t, err)
				assert.Equal(t, test.expected, names)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runTests(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runTests(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
