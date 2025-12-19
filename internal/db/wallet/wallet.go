package wallet

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Wallet struct {
	ID      uuid.UUID `json:"wallet_id"`
	Balance float64   `json:"balance"`
}

func GetWalletByID(c context.Context, pool *pgxpool.Pool, walletID uuid.UUID) (*Wallet, error) {
	var wallet Wallet
	err := pool.QueryRow(c, "SELECT wallet_id, balance FROM wallets WHERE wallet_id = $1", walletID).Scan(&wallet.ID, &wallet.Balance)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func CreateWallet(c context.Context, pool *pgxpool.Pool) (*Wallet, error) {
	var wallet Wallet
	err := pool.QueryRow(c, "INSERT INTO wallets (balance) VALUES (0) RETURNING wallet_id, balance").Scan(&wallet.ID, &wallet.Balance)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}
