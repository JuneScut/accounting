package service

import (
	"context"
	"errors"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
)

type TransactionService struct {
	repo *sqlite.TransactionRepository
}

func NewTransactionService(repo *sqlite.TransactionRepository) *TransactionService {
	return &TransactionService{repo: repo}
}

func (s *TransactionService) List(ctx context.Context, userID int64, txType string) ([]domain.Transaction, error) {
	return s.repo.List(ctx, userID, sqlite.NormalizeTypeFilter(txType))
}

func (s *TransactionService) Create(ctx context.Context, userID int64, tx domain.Transaction) (domain.Transaction, error) {
	if tx.Amount <= 0 {
		return domain.Transaction{}, errors.New("amount must be positive")
	}
	if !tx.ValidType() {
		return domain.Transaction{}, errors.New("invalid transaction type")
	}
	if !tx.ValidSource() {
		return domain.Transaction{}, errors.New("invalid transaction source")
	}
	if !tx.ValidStatus() {
		return domain.Transaction{}, errors.New("invalid transaction status")
	}
	tx.UserID = userID
	return s.repo.Create(ctx, tx)
}

func (s *TransactionService) Get(ctx context.Context, userID int64, id int64) (domain.Transaction, error) {
	return s.repo.Get(ctx, userID, id)
}

func (s *TransactionService) Update(ctx context.Context, userID int64, id int64, tx domain.Transaction) (domain.Transaction, error) {
	if tx.Amount <= 0 {
		return domain.Transaction{}, errors.New("amount must be positive")
	}
	if !tx.ValidType() {
		return domain.Transaction{}, errors.New("invalid transaction type")
	}
	if !tx.ValidSource() {
		return domain.Transaction{}, errors.New("invalid transaction source")
	}
	if !tx.ValidStatus() {
		return domain.Transaction{}, errors.New("invalid transaction status")
	}
	return s.repo.Update(ctx, userID, id, tx)
}

func (s *TransactionService) Delete(ctx context.Context, userID int64, id int64) error {
	return s.repo.Delete(ctx, userID, id)
}
