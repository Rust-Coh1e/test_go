package service

import (
	"context"
	"errors"
	"testing"
	"wallet_service/internal/model"

	"github.com/google/uuid"
)

type mockRepo struct {
	wallet *model.Wallet
	err    error
}

func (m *mockRepo) UpdateBalance(ctx context.Context, op model.WalletOperation) error {
	return m.err
}

func (m *mockRepo) GetBalance(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	return m.wallet, m.err
}

func TestGetBalance_Found(t *testing.T) {

	walletID := uuid.New()
	mockRep := &mockRepo{
		wallet: &model.Wallet{
			ID:      walletID,
			Balance: 120,
		},
	}

	serv := &Service{
		repo: mockRep,
	}

	getWallet, err := serv.GetBalance(context.Background(), walletID)
	if err != nil {
		t.Fail()
	}
	if getWallet.ID != walletID {
		t.Errorf("expected %s got %s", walletID.String(), getWallet.ID.String())
	}

}

func TestGetBalance_NotFound(t *testing.T) {
	mockRep := &mockRepo{wallet: nil, err: nil}
	serv := &Service{repo: mockRep}

	result, err := serv.GetBalance(context.Background(), uuid.New())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil got %v", result)
	}
}

func TestUpdateBalance_Error(t *testing.T) {
	mockRep := &mockRepo{
		err: errors.New("not enough money"),
	}
	serv := &Service{repo: mockRep}

	op := model.WalletOperation{
		WalletID:      uuid.New(),
		OperationType: model.OperWithDraw,
		Amount:        9999,
	}

	err := serv.UpdateBalance(context.Background(), op)
	if err == nil {
		t.Errorf("expected error got nil")
	}
}
