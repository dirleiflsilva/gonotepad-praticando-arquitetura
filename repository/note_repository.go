package repository

import (
	"context"
	"errors"

	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/domain"
)

var ErrNoteNotFound = errors.New("note not found")

// NoteRepository defines the persistence operations used by the application.
type NoteRepository interface {
	Create(ctx context.Context, note domain.Note) (domain.Note, error)
	FindAll(ctx context.Context) ([]domain.Note, error)
	FindByID(ctx context.Context, id int64) (domain.Note, error)
	Update(ctx context.Context, note domain.Note) (domain.Note, error)
	Delete(ctx context.Context, id int64) error
}
