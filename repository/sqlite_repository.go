package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/domain"
)

type SqliteRepository struct {
	db *sql.DB
}

var _ NoteRepository = (*SqliteRepository)(nil)

func NewSqliteRepository(db *sql.DB) *SqliteRepository {
	return &SqliteRepository{db: db}
}

func (r *SqliteRepository) CreateSchema(ctx context.Context) error {
	const query = `
		CREATE TABLE IF NOT EXISTS notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)`

	_, err := r.db.ExecContext(ctx, query)
	return err
}

func (r *SqliteRepository) Create(ctx context.Context, note domain.Note) (domain.Note, error) {
	if note.CreatedAt.IsZero() {
		note.CreatedAt = time.Now().UTC()
	}

	result, err := r.db.ExecContext(
		ctx,
		"INSERT INTO notes (title, content, created_at) VALUES (?, ?, ?)",
		note.Title,
		note.Content,
		note.CreatedAt,
	)
	if err != nil {
		return domain.Note{}, err
	}

	note.ID, err = result.LastInsertId()
	if err != nil {
		return domain.Note{}, err
	}

	return note, nil
}

func (r *SqliteRepository) FindAll(ctx context.Context) ([]domain.Note, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, content, created_at FROM notes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := make([]domain.Note, 0)
	for rows.Next() {
		var note domain.Note
		if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}

	return notes, rows.Err()
}

func (r *SqliteRepository) FindByID(ctx context.Context, id int64) (domain.Note, error) {
	var note domain.Note
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, title, content, created_at FROM notes WHERE id = ?",
		id,
	).Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Note{}, ErrNoteNotFound
	}

	return note, err
}

func (r *SqliteRepository) Update(ctx context.Context, note domain.Note) (domain.Note, error) {
	result, err := r.db.ExecContext(
		ctx,
		"UPDATE notes SET title = ?, content = ? WHERE id = ?",
		note.Title,
		note.Content,
		note.ID,
	)
	if err != nil {
		return domain.Note{}, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return domain.Note{}, err
	}
	if affected == 0 {
		return domain.Note{}, ErrNoteNotFound
	}

	return r.FindByID(ctx, note.ID)
}

func (r *SqliteRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM notes WHERE id = ?", id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNoteNotFound
	}

	return nil
}
