package model

import "github.com/google/uuid"

type Oper string

const (
	OperDeposit  Oper = "DEPOSIT"
	OperWithDraw Oper = "WITHDRAW"
)

type Wallet struct {
	ID      uuid.UUID
	Balance float64
}

type WalletOperation struct {
	WalletID      uuid.UUID
	OperationType Oper // "DEPOSIT" или "WITHDRAW"
	Amount        float64
}
