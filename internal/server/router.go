package server

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"github.com/ten00m/golang-test/internal/server/handlers"
)

func RegisterRoutes(e *echo.Echo, pool *pgxpool.Pool) {
	walletHandler := handlers.NewWalletHandler(pool)
	router := e.Group("/api/v1")

	router.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	router.POST("/wallets/create_wallet", walletHandler.CreateWallet)
	router.GET("/wallets/:id", walletHandler.GetWallet)
	router.POST("/wallets", walletHandler.ChangeAmount)
}
