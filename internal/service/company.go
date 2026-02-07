package service

import (
	"context"

	"XMGolangExercise/internal/events"
	"XMGolangExercise/internal/model"
	"XMGolangExercise/internal/repository"
	"XMGolangExercise/pkg/logger"
	"github.com/google/uuid"
)

type CompanyService interface {
	Create(ctx context.Context, company *model.Company) error
	Get(ctx context.Context, id uuid.UUID) (*model.Company, error)
	Patch(ctx context.Context, id uuid.UUID, patch *model.CompanyPatch) (*model.Company, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type companyService struct {
	repo     repository.CompanyRepository
	producer events.Producer
	logger   logger.Logger
}

func NewCompanyService(repo repository.CompanyRepository, producer events.Producer, log logger.Logger) CompanyService {
	return &companyService{
		repo:     repo,
		producer: producer,
		logger:   log,
	}
}

func (s *companyService) Create(ctx context.Context, company *model.Company) error {
	if err := company.Validate(); err != nil {
		return err
	}

	existing, err := s.repo.GetByName(ctx, company.Name)
	if err != nil && err != repository.ErrCompanyNotFound {
		s.logger.Error("failed to check company name", logger.Error(err))
		return err
	}
	if existing != nil {
		return repository.ErrCompanyExists
	}

	if err := s.repo.Create(ctx, company); err != nil {
		s.logger.Error("failed to create company", logger.Error(err))
		return err
	}

	if err := s.producer.Publish(events.CompanyCreated, company); err != nil {
		s.logger.Error("failed to publish company created event", logger.Error(err))
	}

	s.logger.Info("company created",
		logger.String("id", company.ID.String()),
		logger.String("name", company.Name),
	)

	return nil
}

func (s *companyService) Get(ctx context.Context, id uuid.UUID) (*model.Company, error) {
	company, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == repository.ErrCompanyNotFound {
			return nil, err
		}
		s.logger.Error("failed to get company", logger.Error(err))
		return nil, err
	}

	return company, nil
}

func (s *companyService) Patch(ctx context.Context, id uuid.UUID, patch *model.CompanyPatch) (*model.Company, error) {
	company, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == repository.ErrCompanyNotFound {
			return nil, err
		}
		s.logger.Error("failed to get company for patch", logger.Error(err))
		return nil, err
	}

	if patch.Name != nil && *patch.Name != company.Name {
		existing, err := s.repo.GetByName(ctx, *patch.Name)
		if err != nil && err != repository.ErrCompanyNotFound {
			s.logger.Error("failed to check company name", logger.Error(err))
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, repository.ErrCompanyExists
		}
	}

	if err := company.Patch(patch); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, company); err != nil {
		s.logger.Error("failed to update company", logger.Error(err))
		return nil, err
	}

	if err := s.producer.Publish(events.CompanyUpdated, company); err != nil {
		s.logger.Error("failed to publish company updated event", logger.Error(err))
	}

	s.logger.Info("company patched",
		logger.String("id", company.ID.String()),
		logger.String("name", company.Name),
	)

	return company, nil
}

func (s *companyService) Delete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		if err == repository.ErrCompanyNotFound {
			return err
		}
		s.logger.Error("failed to delete company", logger.Error(err))
		return err
	}

	if err := s.producer.Publish(events.CompanyDeleted, map[string]string{"id": id.String()}); err != nil {
		s.logger.Error("failed to publish company deleted event", logger.Error(err))
	}

	s.logger.Info("company deleted",
		logger.String("id", id.String()),
	)

	return nil
}
