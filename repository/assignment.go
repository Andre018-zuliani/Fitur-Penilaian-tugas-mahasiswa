package repository

import (
	"context"
	"database/sql"
	"errors"
	"session-17/database"
	"session-17/model"
)

type AssignmentRepository interface {
	Create(a *model.Assignment) error
	FindByID(id int) (*model.Assignment, error)
	FindAll() ([]model.Assignment, error)
	Update(a *model.Assignment) error
	Delete(id int) error
}

type assignmentRepository struct {
	db database.PgxIface
}

func NewAssignmentRepository(db database.PgxIface) AssignmentRepository {
	return &assignmentRepository{db: db}
}

// Kolom yang dipakai: title, description, deadline_at
func (r *assignmentRepository) Create(a *model.Assignment) error {
	query := `
		INSERT INTO assignments (title, description, deadline_at, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id
	`
	return r.db.QueryRow(context.Background(), query,
		a.Title, a.Description, a.Deadline,
	).Scan(&a.ID)
}

func (r *assignmentRepository) FindByID(id int) (*model.Assignment, error) {
	query := `
		SELECT id, title, description, deadline_at, created_at, updated_at
		FROM assignments
		WHERE id = $1
	`
	var a model.Assignment
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&a.ID, &a.Title, &a.Description, &a.Deadline, &a.CreatedAt, &a.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, errors.New("assignment not found")
	}
	return &a, err
}

func (r *assignmentRepository) FindAll() ([]model.Assignment, error) {
	query := `
		SELECT id, title, description, deadline_at, created_at, updated_at
		FROM assignments
		ORDER BY id DESC
	`
	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Assignment
	for rows.Next() {
		var a model.Assignment
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.Deadline, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func (r *assignmentRepository) Update(a *model.Assignment) error {
	query := `
		UPDATE assignments
		SET title = $1, description = $2, deadline_at = $3, updated_at = NOW()
		WHERE id = $4
	`
	tag, err := r.db.Exec(context.Background(), query, a.Title, a.Description, a.Deadline, a.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("assignment not found")
	}
	return nil
}

// Hard delete karena tidak ada kolom deleted_at
func (r *assignmentRepository) Delete(id int) error {
	tag, err := r.db.Exec(context.Background(), "DELETE FROM assignments WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("assignment not found")
	}
	return nil
}
