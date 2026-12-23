package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Manicen/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	querySelectNames    = "SELECT name FROM users"
	querySelectDistinct = "SELECT DISTINCT role FROM users"
	colName             = "name"
	colRole             = "role"
	tableUsers          = "users"
)

var (
	errExpectedNames    = errors.New("ExpectedError")
	errExpectedDistinct = errors.New("SelectDistinctError")
)

type rowTestDb struct {
	names       []string
	errExpected error
}

func mockDbRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{colName})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDb{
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

		dbService := db.DBService{DB: sqlDB}

		if row.errExpected != nil {
			mock.ExpectQuery(querySelectNames).WillReturnError(row.errExpected)
		} else {
			mock.ExpectQuery(querySelectNames).WillReturnRows(mockDbRows(row.names))
		}

		names, err := dbService.GetNames()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			require.Nil(t, names, "row: %d", i)
			_ = sqlDB.Close()

			continue
		}

		require.NoError(t, err, "row: %d", i)
		require.Equal(t, row.names, names, "row: %d", i)
		require.NoError(t, mock.ExpectationsWereMet())
		_ = sqlDB.Close()
	}
}

func TestSelectUniqueValues(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDb{
		{
			names:       []string{"admin", "guest"},
			errExpected: nil,
		},
		{
			names:       nil,
			errExpected: errExpectedDistinct,
		},
	}

	for i, row := range testTable {
		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		dbService := db.New(sqlDB)

		if row.errExpected != nil {
			mock.ExpectQuery(querySelectDistinct).WillReturnError(row.errExpected)
		} else {
			mock.ExpectQuery(querySelectDistinct).WillReturnRows(mockDbRows(row.names))
		}

		values, err := dbService.SelectUniqueValues(colRole, tableUsers)
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			require.Nil(t, values, "row: %d", i)
			_ = sqlDB.Close()

			continue
		}

		require.NoError(t, err, "row: %d", i)
		require.Equal(t, row.names, values, "row: %d", i)
		require.NoError(t, mock.ExpectationsWereMet())
		_ = sqlDB.Close()
	}
}
