package db_test

import (
	"database/sql"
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

var (
	errQueryFailed = errors.New("query failed")
	errScanFailed  = errors.New("scan failed")
	errRowsFailed  = errors.New("rows iteration failed")
)

type rowTestDB struct {
	name        string
	setupMock   func(mock sqlmock.Sqlmock)
	wantNames   []string
	wantErr     error
	wantErrNil  bool
	wantNilList bool
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []rowTestDB{
		{
			name: "success",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{colName}).
					AddRow("Ivan").
					AddRow("Gena228")
				mock.ExpectQuery(querySelectNames).WillReturnRows(rows)
			},
			wantNames: []string{"Ivan", "Gena228"},
		},
		{
			name: "empty rows",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{colName})
				mock.ExpectQuery(querySelectNames).WillReturnRows(rows)
			},
			wantNames:   nil,
			wantNilList: true,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(querySelectNames).WillReturnError(errQueryFailed)
			},
			wantErr:     errQueryFailed,
			wantNilList: true,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{colName}).
					AddRow(nil)
				mock.ExpectQuery(querySelectNames).WillReturnRows(rows)
			},
			wantErrNil:  false,
			wantNilList: true,
		},
		{
			name: "rows err",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{colName}).
					AddRow("Ivan").
					RowError(0, errRowsFailed)
				mock.ExpectQuery(querySelectNames).WillReturnRows(rows)
			},
			wantErr:     errRowsFailed,
			wantNilList: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() {
				require.NoError(t, sqlDB.Close())
			}()

			tc.setupMock(mock)

			dbService := db.New(sqlDB)
			names, err := dbService.GetNames()

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				if tc.wantNilList {
					require.Nil(t, names)
				}

				require.NoError(t, mock.ExpectationsWereMet())

				return
			}

			if tc.name == "scan error" {
				require.Error(t, err)
				require.False(t, errors.Is(err, sql.ErrNoRows))
				require.Nil(t, names)
				require.NoError(t, mock.ExpectationsWereMet())

				return
			}

			require.NoError(t, err)
			if tc.wantNilList {
				require.Nil(t, names)
			} else {
				require.Equal(t, tc.wantNames, names)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
