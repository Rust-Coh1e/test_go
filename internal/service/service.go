package service

import (
	"context"
	"wallet_service/internal/model"
	"wallet_service/internal/repository"

	"github.com/google/uuid"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) UpdateBalance(ctx context.Context, op model.WalletOperation) error {
	return s.repo.UpdateBalance(ctx, op)
}

func (s *Service) GetBalance(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	return s.repo.GetBalance(ctx, id)
}
