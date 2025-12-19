package wallet

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	pgxmock "github.com/pashagolub/pgxmock/v3"
)

func newMockPool(t *testing.T) pgxmock.PgxPoolIface {
	t.Helper()
	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	return mock
}

func TestChangeBalanceDeposit(t *testing.T) {
	mock := newMockPool(t)
	defer mock.Close()

	walletID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT balance FROM wallets WHERE wallet_id = $1 FOR UPDATE").
		WithArgs(walletID).
		WillReturnRows(pgxmock.NewRows([]string{"balance"}).AddRow(10.0))
	mock.ExpectQuery("UPDATE wallets SET balance = $1 WHERE wallet_id = $2 RETURNING wallet_id, balance").
		WithArgs(15.0, walletID).
		WillReturnRows(pgxmock.NewRows([]string{"wallet_id", "balance"}).AddRow(walletID, 15.0))
	mock.ExpectCommit()
	mock.ExpectRollback()

	updated, err := ChangeBalance(context.Background(), mock, walletID, OperationDeposit, 5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Balance != 15 {
		t.Fatalf("expected balance 15, got %v", updated.Balance)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestChangeBalanceWithdraw(t *testing.T) {
	mock := newMockPool(t)
	defer mock.Close()

	walletID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT balance FROM wallets WHERE wallet_id = $1 FOR UPDATE").
		WithArgs(walletID).
		WillReturnRows(pgxmock.NewRows([]string{"balance"}).AddRow(20.0))
	mock.ExpectQuery("UPDATE wallets SET balance = $1 WHERE wallet_id = $2 RETURNING wallet_id, balance").
		WithArgs(5.0, walletID).
		WillReturnRows(pgxmock.NewRows([]string{"wallet_id", "balance"}).AddRow(walletID, 5.0))
	mock.ExpectCommit()
	mock.ExpectRollback()

	updated, err := ChangeBalance(context.Background(), mock, walletID, OperationWithdraw, 15)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Balance != 5 {
		t.Fatalf("expected balance 5, got %v", updated.Balance)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestChangeBalanceInsufficientFunds(t *testing.T) {
	mock := newMockPool(t)
	defer mock.Close()

	walletID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT balance FROM wallets WHERE wallet_id = $1 FOR UPDATE").
		WithArgs(walletID).
		WillReturnRows(pgxmock.NewRows([]string{"balance"}).AddRow(5.0))
	mock.ExpectRollback()

	_, err := ChangeBalance(context.Background(), mock, walletID, OperationWithdraw, 10)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestChangeBalanceInvalidOperation(t *testing.T) {
	mock := newMockPool(t)
	defer mock.Close()

	walletID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT balance FROM wallets WHERE wallet_id = $1 FOR UPDATE").
		WithArgs(walletID).
		WillReturnRows(pgxmock.NewRows([]string{"balance"}).AddRow(5.0))
	mock.ExpectRollback()

	_, err := ChangeBalance(context.Background(), mock, walletID, "unknown", 5)
	if err == nil {
		t.Fatal("expected error for invalid operation type")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestChangeBalanceInvalidAmount(t *testing.T) {
	mock := newMockPool(t)
	defer mock.Close()

	walletID := uuid.New()

	_, err := ChangeBalance(context.Background(), mock, walletID, OperationDeposit, 0)
	if err == nil {
		t.Fatal("expected error for non-positive amount")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
