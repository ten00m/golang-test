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

func (h *WalletHandler) ChangeAmount(c echo.Context) error {
	var req struct {
		WalletID      string  `json:"walletId"`
		ValletID      string  `json:"valletId"`
		OperationType string  `json:"operationType"`
		Amount        float64 `json:"amount"`
	}

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	walletIDRaw := req.WalletID
	if walletIDRaw == "" {
		walletIDRaw = req.ValletID
	}

	if walletIDRaw == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "wallet id is required")
	}

	walletID, err := uuid.Parse(walletIDRaw)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid wallet id")
	}

	updatedWallet, err := wallet.ChangeBalance(c.Request().Context(), h.pool, walletID, req.OperationType, req.Amount)

	if errors.Is(err, wallet.ErrInsufficientFunds) {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	} else if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "wallet not found")
	} else if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, updatedWallet)
}
