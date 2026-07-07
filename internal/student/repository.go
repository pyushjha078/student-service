package student

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Pyushj/student-service/internal/domain"
	"github.com/jackc/pgconn"
)

type Repository interface {
	Create(ctx context.Context, student domain.Student) (domain.Student, error)
	List(ctx context.Context) ([]domain.Student, error)
	GetByID(ctx context.Context, id string) (domain.Student, error)
	Delete(ctx context.Context, id string) error
}

type postgresRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Create(ctx context.Context, student domain.Student) (domain.Student, error) {
	const query = `
		INSERT INTO students (id, first_name, last_name, email, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, first_name, last_name, email, created_at, updated_at
	`

	row := r.db.QueryRowContext(ctx, query,
		student.ID,
		student.FirstName,
		student.LastName,
		student.Email,
		student.CreatedAt,
		student.UpdatedAt,
	)

	var created domain.Student
	if err := row.Scan(
		&created.ID,
		&created.FirstName,
		&created.LastName,
		&created.Email,
		&created.CreatedAt,
		&created.UpdatedAt,
	); err != nil {
		if isUniqueViolation(err) {
			return domain.Student{}, ErrEmailTaken
		}
		return domain.Student{}, fmt.Errorf("insert student: %w", err)
	}

	return created, nil
}

func (r *postgresRepository) List(ctx context.Context) ([]domain.Student, error) {
	const query = `
		SELECT id, first_name, last_name, email, created_at, updated_at
		FROM students
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list students: %w", err)
	}
	defer rows.Close()

	students := make([]domain.Student, 0)
	for rows.Next() {
		var student domain.Student
		if err := rows.Scan(
			&student.ID,
			&student.FirstName,
			&student.LastName,
			&student.Email,
			&student.CreatedAt,
			&student.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan student: %w", err)
		}
		students = append(students, student)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate students: %w", err)
	}

	return students, nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id string) (domain.Student, error) {
	const query = `
		SELECT id, first_name, last_name, email, created_at, updated_at
		FROM students
		WHERE id = $1
	`

	var student domain.Student
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&student.ID,
		&student.FirstName,
		&student.LastName,
		&student.Email,
		&student.CreatedAt,
		&student.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Student{}, ErrNotFound
		}
		return domain.Student{}, fmt.Errorf("get student by id: %w", err)
	}

	return student, nil
}

func (r *postgresRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM students WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete student: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted rows: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
