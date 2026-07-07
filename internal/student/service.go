package student

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/Pyushj/student-service/internal/domain"
	"github.com/google/uuid"
)

type Service interface {
	Create(ctx context.Context, input domain.CreateStudentInput) (domain.Student, error)
	List(ctx context.Context) ([]domain.Student, error)
	GetByID(ctx context.Context, id string) (domain.Student, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repository Repository
	now        func() time.Time
	newID      func() string
}

func NewService(repository Repository) Service {
	return &service{
		repository: repository,
		now:        time.Now,
		newID:      func() string { return uuid.NewString() },
	}
}

func (s *service) Create(ctx context.Context, input domain.CreateStudentInput) (domain.Student, error) {
	normalized, err := normalizeInput(input)
	if err != nil {
		return domain.Student{}, err
	}

	now := s.now().UTC()
	student := domain.Student{
		ID:        s.newID(),
		FirstName: normalized.FirstName,
		LastName:  normalized.LastName,
		Email:     normalized.Email,
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := s.repository.Create(ctx, student)
	if err != nil {
		return domain.Student{}, err
	}

	return created, nil
}

func (s *service) List(ctx context.Context) ([]domain.Student, error) {
	return s.repository.List(ctx)
}

func (s *service) GetByID(ctx context.Context, id string) (domain.Student, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Student{}, ErrInvalidPayload
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return domain.Student{}, ErrInvalidPayload
	}
	return s.repository.GetByID(ctx, parsedID.String())
}

func (s *service) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidPayload
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return ErrInvalidPayload
	}
	return s.repository.Delete(ctx, parsedID.String())
}

func normalizeInput(input domain.CreateStudentInput) (domain.CreateStudentInput, error) {
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if input.FirstName == "" || input.LastName == "" || input.Email == "" {
		return domain.CreateStudentInput{}, ErrInvalidPayload
	}
	if len(input.FirstName) > 100 || len(input.LastName) > 100 || len(input.Email) > 254 {
		return domain.CreateStudentInput{}, ErrInvalidPayload
	}
	if _, err := mail.ParseAddress(input.Email); err != nil {
		return domain.CreateStudentInput{}, fmt.Errorf("%w: email must be valid", ErrInvalidPayload)
	}

	return input, nil
}

func IsValidationError(err error) bool {
	return errors.Is(err, ErrInvalidPayload)
}
