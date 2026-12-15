package httpapi

import (
	"errors"
	"net/http"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/gin-gonic/gin"
)

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrStockNotFound),
		errors.Is(err, domain.ErrPortfolioNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidPrice),
		errors.Is(err, domain.ErrInvalidShares),
		errors.Is(err, domain.ErrInvalidWeights),
		errors.Is(err, domain.ErrInvalidWallet),
		errors.Is(err, domain.ErrInvalidFrequency),
		errors.Is(err, domain.ErrInvalidCycles),
		errors.Is(err, domain.ErrInsufficientWallet),
		errors.Is(err, domain.ErrEmptyPortfolio),
		errors.Is(err, domain.ErrInvalidRebalanceMode):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
