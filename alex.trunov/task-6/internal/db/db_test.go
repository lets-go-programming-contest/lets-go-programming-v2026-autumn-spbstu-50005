package db_test

import (
	"errors"
	"testing"

	"github.com/AlEx-Truno/task-6/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var (
	errTest = errors.New("ExpectedError")
	errRows = errors.New("rows iteration failed")
)

type rowTestDB struct {
	names       []string
	errExpected error
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDB{
		{
			names: []string{"Ivan", "Gena228"},
		},
		{
			errExpected: errTest,
		},
	}

	for i, row := range testTable {
		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err, "row: %d, sqlmock.New must not fail", i)

		dbService := db.New(mockDB)

		mock.ExpectQuery("SELECT name FROM users").
			WillReturnRows(mockDBRows(row.names)).
			WillReturnError(row.errExpected)

		names, err := dbService.GetNames()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d, expected error: %v, actual error: %v", i, row.errExpected, err)
			require.Nil(t, names, "row: %d, names must be nil", i)

			continue
		}

		require.NoError(t, err, "row: %d, error must be nil", i)
		require.Equal(t, row.names, names, "row: %d, expected names: %v, actual names: %v", i, row.names, names)
		require.NoError(t, mock.ExpectationsWereMet(), "row: %d, unmet expectations", i)
	}
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
	mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

	names, err := db.New(mockDB).GetNames()
	require.Error(t, err)
	require.Nil(t, names)
}

func TestGetNamesRowsError(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, errRows)
	mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

	names, err := db.New(mockDB).GetNames()
	require.ErrorIs(t, err, errRows)
	require.Nil(t, names)
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
