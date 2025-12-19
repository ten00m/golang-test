package handlers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/ten00m/golang-test/internal/db/wallet"
)

type WalletHandler struct {
	pool *pgxpool.Pool
}

func NewWalletHandler(pool *pgxpool.Pool) *WalletHandler {
	return &WalletHandler{pool: pool}
}

func (h *WalletHandler) CreateWallet(c echo.Context) error {
	wallet, err := wallet.CreateWallet(c.Request().Context(), h.pool)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create wallet")
	}

	c.Response().Header().Set(echo.HeaderLocation, "/wallets/"+wallet.ID.String())
	return c.JSON(http.StatusCreated, wallet)
}

func (h *WalletHandler) GetWallet(c echo.Context) error {
	walletID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid wallet id")
	}

	wallet, err := wallet.GetWalletByID(c.Request().Context(), h.pool, walletID)

	if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "wallet not found")
	} else if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch wallet")
	}

	return c.JSON(http.StatusOK, wallet)
}
