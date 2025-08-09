package postgres

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    _ "github.com/lib/pq"
)

type Repo struct {
    db *sql.DB
}

type ImageRecord struct {
    ID        string
    Status    string
    CreatedAt time.Time
    UpdatedAt time.Time
}

func New(ctx context.Context, host, port, user, password, dbname, sslmode string) (*Repo, error) {
    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", host, port, user, password, dbname, sslmode)
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, err
    }
    if err := db.PingContext(ctx); err != nil {
        return nil, err
    }
    r := &Repo{db: db}
    return r, nil
}

func (r *Repo) ensureSchema(ctx context.Context) error {
    _, err := r.db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS images (
            id TEXT PRIMARY KEY,
            status TEXT NOT NULL,
            created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
            updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
        );
        CREATE INDEX IF NOT EXISTS idx_images_status ON images(status);
    `)
    return err
}

func (r *Repo) UpsertStatus(ctx context.Context, id, status string) error {
    _, err := r.db.ExecContext(ctx, `
        INSERT INTO images (id, status)
        VALUES ($1, $2)
        ON CONFLICT (id)
        DO UPDATE SET status = EXCLUDED.status, updated_at = now();
    `, id, status)
    return err
}

func (r *Repo) GetStatus(ctx context.Context, id string) (string, bool, error) {
    var status string
    err := r.db.QueryRowContext(ctx, `SELECT status FROM images WHERE id = $1`, id).Scan(&status)
    if err == sql.ErrNoRows {
        return "", false, nil
    }
    if err != nil {
        return "", false, err
    }
    return status, true, nil
}


