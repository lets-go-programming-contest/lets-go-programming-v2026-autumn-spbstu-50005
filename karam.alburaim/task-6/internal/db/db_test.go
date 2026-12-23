package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/karam0909/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowsBroken  = errors.New("rows broken")
)

type namesMethod struct {
	title string
	query string
	call  func(db.DBService) ([]string, error)
}

type namesCase struct {
	title     string
	setup     func(expectation *sqlmock.ExpectedQuery)
	wantNames []string
	wantErr   error
	anyErr    bool
}

func namesMethods() []namesMethod {
	return []namesMethod{
		{title: "GetNames", query: "SELECT name FROM users", call: db.DBService.GetNames},
		{title: "GetUniqueNames", query: "SELECT DISTINCT name FROM users", call: db.DBService.GetUniqueNames},
	}
}

func namesCases() []namesCase {
	return []namesCase{
		{
			title: "several rows",
			setup: func(expectation *sqlmock.ExpectedQuery) {
				expectation.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob"))
			},
			wantNames: []string{"Alice", "Bob"},
		},
		{
			title: "no rows",
			setup: func(expectation *sqlmock.ExpectedQuery) {
				expectation.WillReturnRows(sqlmock.NewRows([]string{"name"}))
			},
		},
		{
			title: "query error",
			setup: func(expectation *sqlmock.ExpectedQuery) {
				expectation.WillReturnError(errQueryFailed)
			},
			wantErr: errQueryFailed,
		},
		{
			title: "scan error",
			setup: func(expectation *sqlmock.ExpectedQuery) {
				expectation.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
			},
			anyErr: true,
		},
		{
			title: "rows error",
			setup: func(expectation *sqlmock.ExpectedQuery) {
				expectation.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Alice").RowError(0, errRowsBroken))
			},
			wantErr: errRowsBroken,
		},
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	conn, mock, err := sqlmock.New()
	require.NoError(t, err)

	service := db.New(conn)

	require.Same(t, conn, service.DB)

	mock.ExpectClose()
	require.NoError(t, conn.Close())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestNamesQueries(t *testing.T) {
	t.Parallel()

	for _, method := range namesMethods() {
		for _, testCase := range namesCases() {
			t.Run(method.title+"/"+testCase.title, func(t *testing.T) {
				t.Parallel()

				conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
				require.NoError(t, err)

				testCase.setup(mock.ExpectQuery(method.query))

				names, err := method.call(db.New(conn))

				switch {
				case testCase.wantErr != nil:
					require.ErrorIs(t, err, testCase.wantErr)
					require.Nil(t, names)
				case testCase.anyErr:
					require.Error(t, err)
					require.Nil(t, names)
				default:
					require.NoError(t, err)
					require.Equal(t, testCase.wantNames, names)
				}

				mock.ExpectClose()
				require.NoError(t, conn.Close())
				require.NoError(t, mock.ExpectationsWereMet())
			})
		}
	}
}
