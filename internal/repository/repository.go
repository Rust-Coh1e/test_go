package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"wallet_service/config"
	"wallet_service/internal/model"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Repository interface {
	UpdateBalance(ctx context.Context, op model.WalletOperation) error
	GetBalance(ctx context.Context, id uuid.UUID) (*model.Wallet, error)
}

type DB struct {
	conn *sql.DB
}

func New(cfg *config.Config) (*DB, error) {
	// собрать connString из cfg
	// connString := `postgres://user:password@127.0.0.1:5433/urlshortener?sslmode=disable`
	connString := "postgres://" + cfg.DBUser + ":" + cfg.DBPassword + "@" + cfg.DBHost + ":" + cfg.DBPort + "/" + cfg.DBName + "?sslmode=disable"

	db, err := sql.Open("pgx", connString)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(100)
	db.SetConnMaxLifetime(time.Minute)

	query := `
		CREATE TABLE IF NOT EXISTS wallets (
			id      UUID PRIMARY KEY,
			balance DECIMAL(20,2) NOT NULL DEFAULT 0,
			CONSTRAINT balance_non_negative CHECK (balance >= 0)
		);`

	if _, err := db.Exec(query); err != nil {
		return nil, err
	}

	return &DB{conn: db}, nil
}

func (db *DB) GetBalance(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {

	var wallet model.Wallet

	query := `SELECT id, balance FROM wallets WHERE id = $1`
	err := db.conn.QueryRowContext(ctx, query, id).Scan(&wallet.ID, &wallet.Balance)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &wallet, nil
}

// func (db *DB) UpdateBalance(ctx context.Context, op model.WalletOperation) error {

// 	var wallet model.Wallet

// 	tx, err := db.conn.BeginTx(ctx, nil)
// 	if err != nil {
// 		return err
// 	}
// 	defer tx.Rollback()

// 	query := `SELECT id, balance FROM wallets WHERE id = $1 FOR UPDATE`
// 	// query := `SELECT id, balance FROM wallets WHERE id = $1`

// 	err = tx.QueryRowContext(ctx, query, op.WalletID).Scan(&wallet.ID, &wallet.Balance)

// 	if err == sql.ErrNoRows {
// 		if op.OperationType == model.OperWithDraw {
// 			return errors.New("wallet not found")
// 		}
// 		_, err = tx.ExecContext(ctx,
// 			`INSERT INTO wallets (id, balance) VALUES ($1, $2)`,
// 			op.WalletID, op.Amount)
// 		if err != nil {
// 			return err
// 		}
// 		return tx.Commit()
// 	}

// 	if wallet.Balance-op.Amount < 0 && op.OperationType == model.OperWithDraw {
// 		return errors.New("Not enough money")
// 	}

// 	var newBalance float64
// 	if op.OperationType == model.OperDeposit {
// 		newBalance = wallet.Balance + op.Amount
// 	} else {
// 		newBalance = wallet.Balance - op.Amount
// 	}

// 	_, err = tx.ExecContext(ctx, `UPDATE wallets SET balance = $1 WHERE id = $2`, newBalance, op.WalletID)

// 	if err != nil {
// 		return err
// 	}

// 	tx.Commit()

// 	return nil
// }

func (db *DB) UpdateBalance(ctx context.Context, op model.WalletOperation) error {
	// 1. Определяем сумму — положительная для DEPOSIT, отрицательная для WITHDRAW
	amount := op.Amount
	if op.OperationType == model.OperWithDraw {
		amount = -op.Amount
	}

	result, err := db.conn.ExecContext(ctx,
		`UPDATE wallets SET balance = balance + $1 WHERE id = $2`,
		amount, op.WalletID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {

		if op.OperationType == model.OperWithDraw {
			return errors.New("wallet not found")
		}
		_, err = db.conn.ExecContext(ctx,
			`INSERT INTO wallets (id, balance) 
			VALUES ($1, $2)
			ON CONFLICT (id) DO UPDATE SET balance = wallets.balance + $2`,
			op.WalletID, op.Amount,
		)
		return err
	}

	return nil
}
