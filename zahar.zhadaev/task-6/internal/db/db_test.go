package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	dbpkg "task-6/internal/db"
)

var (
	errQuery = errors.New("query failure")
	errRows  = errors.New("rows failure")
)

func TestDBService_Queries(t *testing.T) {
	t.Parallel()

	operations := []struct {
		title string
		stmt  string
		run   func(dbpkg.DBService) ([]string, error)
	}{
		{
			title: "GetNames",
			stmt:  "SELECT name FROM users",
			run:   dbpkg.DBService.GetNames,
		},
		{
			title: "GetUniqueNames",
			stmt:  "SELECT DISTINCT name FROM users",
			run:   dbpkg.DBService.GetUniqueNames,
		},
	}

	for _, op := range operations {
		t.Run(op.title, func(t *testing.T) {
			t.Parallel()

			cases := []struct {
				name     string
				prepare  func(mock sqlmock.Sqlmock)
				want     []string
				wantErr  error
				wantPart string
			}{
				{
					name: "returns rows",
					prepare: func(mock sqlmock.Sqlmock) {
						rows := sqlmock.NewRows([]string{"name"}).
							AddRow("Ivan").
							AddRow("Anna")
						mock.ExpectQuery(op.stmt).WillReturnRows(rows)
					},
					want: []string{"Ivan", "Anna"},
				},
				{
					name: "empty table",
					prepare: func(mock sqlmock.Sqlmock) {
						rows := sqlmock.NewRows([]string{"name"})
						mock.ExpectQuery(op.stmt).WillReturnRows(rows)
					},
					want: nil,
				},
				{
					name: "query fails",
					prepare: func(mock sqlmock.Sqlmock) {
						mock.ExpectQuery(op.stmt).WillReturnError(errQuery)
					},
					wantErr:  errQuery,
					wantPart: "db query",
				},
				{
					name: "scan fails",
					prepare: func(mock sqlmock.Sqlmock) {
						rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
						mock.ExpectQuery(op.stmt).WillReturnRows(rows)
					},
					wantPart: "rows scanning",
				},
				{
					name: "iteration fails",
					prepare: func(mock sqlmock.Sqlmock) {
						rows := sqlmock.NewRows([]string{"name"}).
							AddRow("Ivan").
							AddRow("Anna").
							RowError(1, errRows)
						mock.ExpectQuery(op.stmt).WillReturnRows(rows)
					},
					wantErr:  errRows,
					wantPart: "rows error",
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()

					conn, mock, err := sqlmock.New(
						sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
					)
					require.NoError(t, err)

					t.Cleanup(func() {
						require.NoError(t, mock.ExpectationsWereMet())
					})

					tc.prepare(mock)

					got, err := op.run(dbpkg.New(conn))
					require.Equal(t, tc.want, got)

					switch {
					case tc.wantErr != nil:
						require.ErrorIs(t, err, tc.wantErr)
					case tc.wantPart == "":
						require.NoError(t, err)
					default:
						require.Error(t, err)
					}

					if tc.wantPart != "" {
						require.ErrorContains(t, err, tc.wantPart)
					}
				})
			}
		})
	}
}
