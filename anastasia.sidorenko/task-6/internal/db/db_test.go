package db

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

const (
	colName = "name"

	errFailCreating = "can't create a mock of database: %s"
	errQueryFailed  = "expected query error"
	errRowScan      = "row scan error"
	errRowsIter     = "rows iteration error"

	queryGetNames       = "SELECT name FROM users"
	queryGetUniqueNames = "SELECT DISTINCT name FROM users"

	msgExpectedErr   = "row: %d, expected error: %w, actual error: %w"
	msgNilNames      = "row: %d, names must be nil"
	msgScanOrRowErr  = "row: %d, expected error from scan or rows.Err"
	msgNoErr         = "row: %d, error must be nil"
	msgExpectedNames = "row: %d, expected names: %v, actual names: %v"
)

type rowsDBTest struct {
	query   string
	names   []string
	errExp  error
	scanErr bool
	rowErr  bool
}

var testTable = []rowsDBTest{
	{
		query: queryGetNames,
		names: []string{"Иван", "Василий", "Анна", "Леонид", "Лара2"},
	},
	{
		query: queryGetUniqueNames,
		names: []string{"Иван", "Анна"},
	},
	{
		query: queryGetNames,
		names: nil,
	},
	{
		query: queryGetUniqueNames,
		names: nil,
	},
	{
		query:  queryGetNames,
		errExp: errors.New(errQueryFailed),
	},
	{
		query:  queryGetUniqueNames,
		errExp: errors.New(errQueryFailed),
	},
	{
		query:   queryGetNames,
		scanErr: true,
	},
	{
		query:   queryGetUniqueNames,
		scanErr: true,
	},
	{
		query:  queryGetNames,
		rowErr: true,
	},
	{
		query:  queryGetUniqueNames,
		rowErr: true,
	},
}

func mockRows(row rowsDBTest) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{colName})

	if row.scanErr {
		rows.AddRow(nil)

		return rows
	}

	for _, name := range row.names {
		rows.AddRow(name)
	}

	if row.rowErr {
		rows.AddRow("Иван")
		rows.RowError(0, errors.New(errRowsIter))
	}

	return rows
}

func setupQueryMock(mock sqlmock.Sqlmock, row rowsDBTest) {
	exp := mock.ExpectQuery(row.query)
	if row.errExp != nil {
		exp.WillReturnError(row.errExp)

		return
	}
	exp.WillReturnRows(mockRows(row))
}

func requireQueryResult(t *testing.T, row rowsDBTest, index int, names []string, err error) {
	if row.errExp != nil {
		require.ErrorIs(t, err, row.errExp, msgExpectedErr, index, row.errExp, err)
		require.Nil(t, names, msgNilNames, index)

		return
	}

	if row.scanErr || row.rowErr {
		require.Error(t, err, msgScanOrRowErr, index)
		require.Nil(t, names, msgNilNames, index)

		return
	}

	require.NoError(t, err, msgNoErr, index)
	require.Equal(t, row.names, names, msgExpectedNames, index, row.names, names)
}

func TestGetNames(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		require.FailNow(t, errFailCreating, err.Error())
	}
	defer mockDB.Close()

	service := New(mockDB)

	for i, row := range testTable {
		if row.query != queryGetNames {
			continue
		}
		setupQueryMock(mock, row)
		names, callErr := service.GetNames()
		requireQueryResult(t, row, i, names, callErr)
		require.NoError(t, mock.ExpectationsWereMet())
	}
}

func TestGetUniqueNames(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		require.FailNow(t, errFailCreating, err.Error())
	}
	defer mockDB.Close()

	service := New(mockDB)

	for i, row := range testTable {
		if row.query != queryGetUniqueNames {
			continue
		}
		setupQueryMock(mock, row)
		names, callErr := service.GetUniqueNames()
		requireQueryResult(t, row, i, names, callErr)
		require.NoError(t, mock.ExpectationsWereMet())
	}
}
