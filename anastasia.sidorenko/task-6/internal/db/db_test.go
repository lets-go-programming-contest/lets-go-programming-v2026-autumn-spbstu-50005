package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	myDB "github.com/sidorenkoanastasia-ca/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	colName        = "name"
	sampleUserName = "Иван"

	errFailCreating = "can't create a mock of database: %s"

	queryGetNames       = "SELECT name FROM users"
	queryGetUniqueNames = "SELECT DISTINCT name FROM users"

	msgExpectedErr   = "row: %d, expected error: %w, actual error: %w"
	msgNilNames      = "row: %d, names must be nil"
	msgScanOrRowErr  = "row: %d, expected error from scan or rows.Err"
	msgNoErr         = "row: %d, error must be nil"
	msgExpectedNames = "row: %d, expected names: %v, actual names: %v"
	msgExpectations  = "row: %d, unmet sqlmock expectations: %w"
)

var (
	errQueryFailed = errors.New("expected query error")
	errRowsIter    = errors.New("rows iteration error")
)

type rowsDBTest struct {
	query   string
	names   []string
	errExp  error
	scanErr bool
	rowErr  bool
}

func getNamesTestTable() []rowsDBTest {
	return []rowsDBTest{
		{
			query: queryGetNames,
			names: []string{"Иван", "Василий", "Анна", "Леонид", "Лара2"},
		},
		{
			query: queryGetNames,
			names: nil,
		},
		{
			query:  queryGetNames,
			errExp: errQueryFailed,
		},
		{
			query:   queryGetNames,
			scanErr: true,
		},
		{
			query:  queryGetNames,
			rowErr: true,
		},
	}
}

func getUniqueNamesTestTable() []rowsDBTest {
	return []rowsDBTest{
		{
			query: queryGetUniqueNames,
			names: []string{"Иван", "Анна"},
		},
		{
			query: queryGetUniqueNames,
			names: nil,
		},
		{
			query:  queryGetUniqueNames,
			errExp: errQueryFailed,
		},
		{
			query:   queryGetUniqueNames,
			scanErr: true,
		},
		{
			query:  queryGetUniqueNames,
			rowErr: true,
		},
	}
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
		rows.AddRow(sampleUserName)
		rows.RowError(0, errRowsIter)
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
	t.Helper()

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
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	if err != nil {
		require.FailNow(t, errFailCreating, err.Error())
	}

	defer mockDB.Close()

	service := myDB.New(mockDB)

	for i, row := range getNamesTestTable() {
		if row.query != queryGetNames {
			continue
		}

		setupQueryMock(mock, row)

		names, callErr := service.GetNames()

		requireQueryResult(t, row, i, names, callErr)
		require.NoError(t, mock.ExpectationsWereMet(), msgExpectations, i)
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	if err != nil {
		require.FailNow(t, errFailCreating, err.Error())
	}

	defer mockDB.Close()

	service := myDB.New(mockDB)

	for i, row := range getUniqueNamesTestTable() {
		if row.query != queryGetUniqueNames {
			continue
		}

		setupQueryMock(mock, row)

		names, callErr := service.GetUniqueNames()

		requireQueryResult(t, row, i, names, callErr)
		require.NoError(t, mock.ExpectationsWereMet(), msgExpectations, i)
	}
}
