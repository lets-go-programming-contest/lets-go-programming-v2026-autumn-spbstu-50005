package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	dbpkg "github.com/Zahar-Z-V/task-6/internal/db"
)

const (
	queryAllNames      = "SELECT name FROM users"
	queryDistinctNames = "SELECT DISTINCT name FROM users"
	colName            = "name"
)

type dbSpec struct {
	label      string
	buildRows  func() *sqlmock.Rows
	queryErr   error
	wantValues []string
	wantErrIs  error
	wantErrSub string
}

func buildDBSpecs(sample []string, errQuery, errIter error) []dbSpec {
	return []dbSpec{
		{
			label: "ok_multiple",
			buildRows: func() *sqlmock.Rows {
				rows := sqlmock.NewRows([]string{colName})
				for _, item := range sample {
					rows.AddRow(item)
				}

				return rows
			},
			wantValues: sample,
		},
		{
			label: "ok_empty",
			buildRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{colName})
			},
		},
		{
			label:      "err_query",
			queryErr:   errQuery,
			wantErrIs:  errQuery,
			wantErrSub: "db query:",
		},
		{
			label: "err_scan",
			buildRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{colName}).AddRow(nil)
			},
			wantErrSub: "rows scanning:",
		},
		{
			label: "err_rows",
			buildRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{colName}).
					AddRow("Zahar").
					RowError(0, errIter)
			},
			wantErrIs:  errIter,
			wantErrSub: "rows error:",
		},
	}
}

func execDBMatrix(
	t *testing.T,
	sqlText string,
	sample []string,
	call func(dbpkg.DBService) ([]string, error),
) {
	t.Helper()

	errQuery := errors.New("query failed")
	errIter := errors.New("iteration failed")

	for _, spec := range buildDBSpecs(sample, errQuery, errIter) {
		t.Run(spec.label, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() {
				require.NoError(t, mock.ExpectationsWereMet())
				require.NoError(t, conn.Close())
			})

			exp := mock.ExpectQuery(sqlText)
			if spec.queryErr != nil {
				exp.WillReturnError(spec.queryErr)
			} else {
				exp.WillReturnRows(spec.buildRows())
			}

			got, err := call(dbpkg.New(conn))

			if spec.wantErrSub != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, spec.wantErrSub)
				if spec.wantErrIs != nil {
					require.ErrorIs(t, err, spec.wantErrIs)
				}
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, spec.wantValues, got)
		})
	}
}

func TestDBServiceGetNames(t *testing.T) {
	t.Parallel()

	execDBMatrix(t, queryAllNames, []string{"Elena", "Zahar", "Elena"}, dbpkg.DBService.GetNames)
}

func TestDBServiceGetUniqueNames(t *testing.T) {
	t.Parallel()

	execDBMatrix(t, queryDistinctNames, []string{"Elena", "Zahar"}, dbpkg.DBService.GetUniqueNames)
}
