// Package db предоставляет доступ к пользователям в базе данных.
package db

import (
	"database/sql"
	"fmt"
)

// Database описывает минимальный интерфейс базы данных, нужный сервису.
type Database interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

// Service работает с базой данных через интерфейс Database.
type Service struct {
	DB Database
}

// New создаёт Service поверх переданной базы данных.
func New(db Database) Service {
	return Service{DB: db}
}

// GetNames возвращает имена всех пользователей из таблицы users.
func (service Service) GetNames() ([]string, error) {
	query := "SELECT name FROM users"

	rows, err := service.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query names: %w", err)
	}

	defer func() { _ = rows.Close() }()

	var names []string

	for rows.Next() {
		var name string

		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan name: %w", err)
		}

		names = append(names, name)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate names: %w", err)
	}

	return names, nil
}
