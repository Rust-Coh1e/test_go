package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"wallet_service/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type mockService struct {
	wallet *model.Wallet
	err    error
}

func (m *mockService) UpdateBalance(ctx context.Context, op model.WalletOperation) error {
	return m.err
}

func (m *mockService) GetBalance(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	return m.wallet, m.err
}

func TestUpdateWallet_Success(t *testing.T) {
	walletID := uuid.New()
	mockServ := &mockService{
		wallet: &model.Wallet{
			ID:      walletID,
			Balance: 120,
		},
	}

	testHandler := New(mockServ)

	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.POST("/api/v1/wallet", testHandler.UpdateWallet)

	body := bytes.NewBufferString(`{"valletId": "` + walletID.String() + `", "operationType": "DEPOSIT", "amount": 100}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Проверяем ответ:
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", w.Code)
	}
}

func TestUpdateWallet_InvalidJSON(t *testing.T) {
	walletID := uuid.New()
	mockServ := &mockService{
		wallet: &model.Wallet{
			ID:      walletID,
			Balance: 120,
		},
	}

	testHandler := New(mockServ)

	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.POST("/api/v1/wallet", testHandler.UpdateWallet)

	body := bytes.NewBufferString(`{not valid json!!!}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Проверяем ответ:
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 got %d", w.Code)
	}
}
