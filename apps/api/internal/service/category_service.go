package service

import (
	"context"
	"errors"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
)

type CategoryService struct {
	repo *sqlite.CategoryRepository
}

func NewCategoryService(repo *sqlite.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) List(ctx context.Context) ([]domain.Category, error) {
	return s.repo.List(ctx)
}

func (s *CategoryService) Create(ctx context.Context, category domain.Category) (domain.Category, error) {
	if category.Name == "" {
		return domain.Category{}, errors.New("name is required")
	}
	if !category.ValidType() {
		return domain.Category{}, errors.New("invalid category type")
	}
	if !category.IsActive {
		category.IsActive = true
	}
	return s.repo.Create(ctx, category)
}

func (s *CategoryService) Update(ctx context.Context, id int64, category domain.Category) (domain.Category, error) {
	if category.Name == "" {
		return domain.Category{}, errors.New("name is required")
	}
	if !category.ValidType() {
		return domain.Category{}, errors.New("invalid category type")
	}
	return s.repo.Update(ctx, id, category)
}
