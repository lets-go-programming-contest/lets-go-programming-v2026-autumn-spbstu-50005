package db

import (
	"database/sql"
	"fmt"
)

type Database interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

type DBService struct {
	DB Database
}

func New(db Database) DBService {
	return DBService{DB: db}
}

func (service DBService) GetNames() ([]string, error) {
	return service.fetchColumn("SELECT name FROM users")
}

func (service DBService) GetUniqueNames() ([]string, error) {
	return service.fetchColumn("SELECT DISTINCT name FROM users")
}

func (service DBService) fetchColumn(query string) ([]string, error) {
	rows, err := service.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("select names: %w", err)
	}

	defer func() {
		_ = rows.Close()
	}()

	var list []string

	for rows.Next() {
		var value string

		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("scan name: %w", err)
		}

		list = append(list, value)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	return list, nil
}
