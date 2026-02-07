package repository

import (
	"context"
	"errors"
	"strings"

	"XMGolangExercise/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCompanyNotFound = errors.New("company not found")
	ErrCompanyExists   = errors.New("company with this name already exists")
)

type CompanyRepository interface {
	Create(ctx context.Context, company *model.Company) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Company, error)
	GetByName(ctx context.Context, name string) (*model.Company, error)
	Update(ctx context.Context, company *model.Company) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type companyRepository struct {
	db *pgxpool.Pool
}

func NewCompanyRepository(db *pgxpool.Pool) CompanyRepository {
	return &companyRepository{db: db}
}

func (r *companyRepository) Create(ctx context.Context, company *model.Company) error {
	query := `
		INSERT INTO companies (id, name, description, employees_amount, registered, type)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.Exec(ctx, query,
		company.ID,
		company.Name,
		company.Description,
		company.EmployeesAmount,
		company.Registered,
		string(company.Type),
	)

	if err != nil {
		if isDuplicateKeyError(err) {
			return ErrCompanyExists
		}
		return err
	}

	return nil
}

func (r *companyRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Company, error) {
	query := `
		SELECT id, name, description, employees_amount, registered, type
		FROM companies
		WHERE id = $1
	`

	var company model.Company
	var description *string
	var companyType string

	err := r.db.QueryRow(ctx, query, id).Scan(
		&company.ID,
		&company.Name,
		&description,
		&company.EmployeesAmount,
		&company.Registered,
		&companyType,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCompanyNotFound
		}
		return nil, err
	}

	company.Description = description
	company.Type = model.CompanyType(companyType)

	return &company, nil
}

func (r *companyRepository) GetByName(ctx context.Context, name string) (*model.Company, error) {
	query := `
		SELECT id, name, description, employees_amount, registered, type
		FROM companies
		WHERE name = $1
	`

	var company model.Company
	var description *string
	var companyType string

	err := r.db.QueryRow(ctx, query, name).Scan(
		&company.ID,
		&company.Name,
		&description,
		&company.EmployeesAmount,
		&company.Registered,
		&companyType,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCompanyNotFound
		}
		return nil, err
	}

	company.Description = description
	company.Type = model.CompanyType(companyType)

	return &company, nil
}

func (r *companyRepository) Update(ctx context.Context, company *model.Company) error {
	query := `
		UPDATE companies
		SET name = $2, description = $3, employees_amount = $4, registered = $5, type = $6
		WHERE id = $1
	`

	commandTag, err := r.db.Exec(ctx, query,
		company.ID,
		company.Name,
		company.Description,
		company.EmployeesAmount,
		company.Registered,
		string(company.Type),
	)

	if err != nil {
		if isDuplicateKeyError(err) {
			return ErrCompanyExists
		}
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrCompanyNotFound
	}

	return nil
}

func (r *companyRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM companies WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrCompanyNotFound
	}

	return nil
}

func isDuplicateKeyError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint")
}
