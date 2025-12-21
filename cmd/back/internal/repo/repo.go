package repo

import (
	"context"
	"database/sql"
	"testnotes/cmd/back/internal/app"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(rawDB *sql.DB) *Repository {
	return &Repository{db: rawDB}
}

func (r *Repository) GetNoteFromDB(ctx context.Context, note app.Note) (app.Note, error) {
	query := `select * from notes where id=$1`
	err := r.db.QueryRowContext(ctx, query, note.Id).Scan(&note.Id, &note.Text,
		&note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		return app.Note{}, err
	}
	return note, nil
}

func (r *Repository) GetNotesFromDB(ctx context.Context) ([]app.Note, error) {
	query := `select * from notes`
	row, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return []app.Note{}, err
	}
	var notes []app.Note
	for row.Next() {
		var note app.Note
		err := row.Scan(&note.Id, &note.Text,
			&note.CreatedAt, &note.UpdatedAt, &note.Id)
		if err != nil {
			return []app.Note{}, err
		}
		notes = append(notes, note)
	}
	return notes, nil
}

func (r *Repository) DeleteNoteFromDB(ctx context.Context, note app.Note) error {
	query := `delete from notes where id=$1`
	_, err := r.db.ExecContext(ctx, query, note.Id)
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) AddNoteToDB(ctx context.Context, note app.Note) (app.Note, error) {
	query := `insert into notes(id, text) values($1, $2) returning *`
	err := r.db.QueryRowContext(ctx, query, note.Id, note.Text).Scan(&note.Id, &note.Text, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		return app.Note{}, err
	}

	return note, nil
}
