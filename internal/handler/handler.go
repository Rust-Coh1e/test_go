package handler

import (
	"context"
	"log"
	"net/http"
	"wallet_service/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ServiceInterface interface {
	UpdateBalance(ctx context.Context, op model.WalletOperation) error
	GetBalance(ctx context.Context, id uuid.UUID) (*model.Wallet, error)
}

type WalletRequest struct {
	ValletId      uuid.UUID  `json:"valletId" binding:"required"`
	OperationType model.Oper `json:"operationType" binding:"required"`
	Amount        float64    `json:"amount" binding:"required,gt=0"`
}

type Handler struct {
	service ServiceInterface
}

func New(s ServiceInterface) *Handler {
	return &Handler{service: s}
}

func (h *Handler) UpdateWallet(c *gin.Context) {

	var req WalletRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "amount must be positive"})
		return
	}

	op := model.WalletOperation{
		WalletID:      req.ValletId,
		OperationType: req.OperationType,
		Amount:        req.Amount,
	}

	if err := h.service.UpdateBalance(c.Request.Context(), op); err != nil {
		log.Printf("UpdateBalance error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) GetBalance(c *gin.Context) {

	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var resp *model.Wallet
	resp, err = h.service.GetBalance(c.Request.Context(), id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if resp == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "wallet not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "balance": resp.Balance})
}
