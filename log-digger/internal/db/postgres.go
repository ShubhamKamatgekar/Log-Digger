package db

import (
    "context"

    "github.com/jackc/pgx/v5"
)

var Conn *pgx.Conn

func InitPostgres() error {
    conn, err := pgx.Connect(
        context.Background(),
        "postgres://admin:password@localhost:5432/logsdb",
    )

    if err != nil {
        return err
    }

    Conn = conn

    query := `
    CREATE TABLE IF NOT EXISTS logs (
        id TEXT PRIMARY KEY,
        service TEXT,
        level TEXT,
        message TEXT,
        timestamp TIMESTAMP
    );

    CREATE INDEX IF NOT EXISTS idx_logs_timestamp
    ON logs(timestamp);

    CREATE INDEX IF NOT EXISTS idx_logs_service
    ON logs(service);

    CREATE INDEX IF NOT EXISTS idx_logs_level
    ON logs(level);

    CREATE INDEX IF NOT EXISTS idx_logs_message
    ON logs USING GIN(to_tsvector('english', message));
    `

    _, err = Conn.Exec(context.Background(), query)
    return err
}
