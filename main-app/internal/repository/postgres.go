package repository

import (
	"database/sql"
	"fmt"
	"context"
	
	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) PostDBTest(ctx context.Context, message string) error {
	querry := `INSERT INTO messages (content) VALUES ($1)`

	_, err := r.db.ExecContext(ctx, querry, message)
	if err != nil {
		return fmt.Errorf("Error occured during insertion: %w", err)
	}

	return nil
}

func (r *PostgresRepository) GetAllMessages(ctx context.Context) ([]string, error){
	querry := `SELECT content FROM messages ORDER BY id DESC`

	rows, err := r.db.QueryContext(ctx, querry)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	var messages []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		messages = append(messages, content)
	}

	return messages, nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

func (r *PostgresRepository) Close() error {
	return r.db.Close()
}