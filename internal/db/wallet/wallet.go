package wallet

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Wallet struct {
	ID      uuid.UUID `json:"wallet_id"`
	Balance float64   `json:"balance"`
}

type Pool interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var ErrInsufficientFunds = errors.New("insufficient funds")

const (
	OperationDeposit  = "DEPOSIT"
	OperationWithdraw = "WITHDRAW"
)

func GetWalletByID(c context.Context, pool Pool, walletID uuid.UUID) (*Wallet, error) {
	var wallet Wallet
	err := pool.QueryRow(c, "SELECT wallet_id, balance FROM wallets WHERE wallet_id = $1", walletID).Scan(&wallet.ID, &wallet.Balance)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func CreateWallet(c context.Context, pool Pool) (*Wallet, error) {
	var wallet Wallet
	err := pool.QueryRow(c, "INSERT INTO wallets (balance) VALUES (0) RETURNING wallet_id, balance").Scan(&wallet.ID, &wallet.Balance)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func ChangeBalance(c context.Context, pool Pool, walletID uuid.UUID, operation string, amount float64) (*Wallet, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	upperOp := strings.ToUpper(operation)
	tx, err := pool.Begin(c)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(c)

	var currentBalance float64
	if err := tx.QueryRow(c, "SELECT balance FROM wallets WHERE wallet_id = $1 FOR UPDATE", walletID).Scan(&currentBalance); err != nil {
		return nil, err
	}

	var newBalance float64
	switch upperOp {
	case OperationDeposit:
		newBalance = currentBalance + amount
	case OperationWithdraw:
		newBalance = currentBalance - amount
		if newBalance < 0 {
			return nil, ErrInsufficientFunds
		}
	default:
		return nil, errors.New("invalid operation type")
	}

	var updated Wallet
	if err := tx.QueryRow(c, "UPDATE wallets SET balance = $1 WHERE wallet_id = $2 RETURNING wallet_id, balance", newBalance, walletID).Scan(&updated.ID, &updated.Balance); err != nil {
		return nil, err
	}

	if err := tx.Commit(c); err != nil {
		return nil, err
	}

	return &updated, nil
}
