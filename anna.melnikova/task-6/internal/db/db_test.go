package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/g0disd3ad/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows iteration failed")
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	const expectedQuery = "^SELECT name FROM users$"

	testCases := []struct {
		name        string
		prepareMock func(sqlMock sqlmock.Sqlmock)
		want        []string
		wantErr     string
	}{
		{
			name: "success",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob")
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    []string{"Alice", "Bob"},
			wantErr: "",
		},
		{
			name: "empty result",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: "",
		},
		{
			name: "query error",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				sqlMock.ExpectQuery(expectedQuery).WillReturnError(errQuery)
			},
			want:    nil,
			wantErr: "db query",
		},
		{
			name: "scan error on null value",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: "rows scanning",
		},
		{
			name: "rows iteration error",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob").
					RowError(1, errRows)
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: "rows error",
		},
	}

	for _, testCase := range testCases {
		currentCase := testCase

		t.Run(currentCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			currentCase.prepareMock(sqlMock)

			sqlMock.ExpectClose()

			t.Cleanup(func() {
				require.NoError(t, mockDB.Close())
				require.NoError(t, sqlMock.ExpectationsWereMet())
			})

			service := db.New(mockDB)

			names, err := service.GetNames()

			if currentCase.wantErr != "" {
				require.ErrorContains(t, err, currentCase.wantErr)
				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, currentCase.want, names)
			}
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	const expectedQuery = "^SELECT DISTINCT name FROM users$"

	testCases := []struct {
		name        string
		prepareMock func(sqlMock sqlmock.Sqlmock)
		want        []string
		wantErr     string
	}{
		{
			name: "success",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Charlie")
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    []string{"Alice", "Charlie"},
			wantErr: "",
		},
		{
			name: "empty result",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: "",
		},
		{
			name: "query error",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				sqlMock.ExpectQuery(expectedQuery).WillReturnError(errQuery)
			},
			want:    nil,
			wantErr: "db query",
		},
		{
			name: "scan error on null value",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: "rows scanning",
		},
		{
			name: "rows iteration error",
			prepareMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Charlie").
					RowError(1, errRows)
				sqlMock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: "rows error",
		},
	}

	for _, testCase := range testCases {
		currentCase := testCase

		t.Run(currentCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			currentCase.prepareMock(sqlMock)

			sqlMock.ExpectClose()

			t.Cleanup(func() {
				require.NoError(t, mockDB.Close())
				require.NoError(t, sqlMock.ExpectationsWereMet())
			})

			service := db.New(mockDB)

			names, err := service.GetUniqueNames()

			if currentCase.wantErr != "" {
				require.ErrorContains(t, err, currentCase.wantErr)
				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, currentCase.want, names)
			}
		})
	}
}
