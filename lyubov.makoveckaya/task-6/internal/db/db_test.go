package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Manicen/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	querySelectNames = "SELECT name FROM users"
	colName          = "name"
)

var errExpectedNames = errors.New("ExpectedError")

type rowTestDB struct {
	names       []string
	errExpected error
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{colName})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDB{
		{
			names:       []string{"Ivan", "Gena228"},
			errExpected: nil,
		},
		{
			names:       nil,
			errExpected: errExpectedNames,
		},
	}

	for i, row := range testTable {
		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		dbService := db.New(sqlDB)

		if row.errExpected != nil {
			mock.ExpectQuery(querySelectNames).WillReturnError(row.errExpected)
		} else {
			mock.ExpectQuery(querySelectNames).WillReturnRows(mockDBRows(row.names))
		}

		names, err := dbService.GetNames()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			require.Nil(t, names, "row: %d", i)
			require.NoError(t, mock.ExpectationsWereMet(), "row: %d", i)
			require.NoError(t, sqlDB.Close(), "row: %d", i)

			continue
		}

		require.NoError(t, err, "row: %d", i)
		require.Equal(t, row.names, names, "row: %d", i)
		require.NoError(t, mock.ExpectationsWereMet(), "row: %d", i)
		require.NoError(t, sqlDB.Close(), "row: %d", i)
	}
}
