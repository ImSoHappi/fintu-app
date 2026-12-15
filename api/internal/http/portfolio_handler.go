// Package httpapi exposes Fintu's REST endpoints using Gin.
package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ImSoHappi/fintu-app/api/internal/portfolio"
	"github.com/ImSoHappi/fintu-app/api/internal/stock"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

const defaultRemainingCycles = 4

type updatePortfolioRequest struct {
	WalletBalance string `json:"walletBalance" binding:"required"`
}

type allocationItemRequest struct {
	Symbol       string `json:"symbol" binding:"required"`
	Shares       string `json:"shares" binding:"required"`
	TargetWeight string `json:"targetWeight" binding:"required"`
}

type setAllocationsRequest struct {
	Allocations []allocationItemRequest `json:"allocations" binding:"required"`
}

type updateSmartConfigRequest struct {
	Enabled   bool   `json:"enabled"`
	Frequency string `json:"frequency" binding:"required"`
}

type executeRebalanceRequest struct {
	Mode            string `json:"mode" binding:"required"`
	RemainingCycles int    `json:"remainingCycles"`
}

// PortfolioHandler exposes HTTP endpoints for portfolio resources.
type PortfolioHandler struct {
	svc *portfolio.Service
}

// NewPortfolioHandler constructs a PortfolioHandler.
func NewPortfolioHandler(svc *portfolio.Service) *PortfolioHandler {
	return &PortfolioHandler{svc: svc}
}

func (h *PortfolioHandler) get(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	cycles := parsePositiveIntQuery(c, "remainingCycles", defaultRemainingCycles)
	summary, err := h.svc.GetSummary(c.Request.Context(), id, cycles)
	if err != nil {
		respondPortfolioError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *PortfolioHandler) update(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req updatePortfolioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "walletBalance is required"})
		return
	}
	balance, err := decimal.NewFromString(req.WalletBalance)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid decimal walletBalance"})
		return
	}
	if _, err := h.svc.UpdateWalletBalance(c.Request.Context(), id, balance); err != nil {
		respondPortfolioError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, defaultRemainingCycles)
	if err != nil {
		respondPortfolioError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *PortfolioHandler) setAllocations(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req setAllocationsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "allocations payload is invalid"})
		return
	}

	inputs := make([]portfolio.AllocationInput, 0, len(req.Allocations))
	for _, item := range req.Allocations {
		shares, err := decimal.NewFromString(item.Shares)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid decimal shares for " + item.Symbol})
			return
		}
		weight, err := decimal.NewFromString(item.TargetWeight)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid decimal targetWeight for " + item.Symbol})
			return
		}
		inputs = append(inputs, portfolio.AllocationInput{
			Symbol:       item.Symbol,
			Shares:       shares,
			TargetWeight: weight,
		})
	}

	if _, err := h.svc.SetAllocations(c.Request.Context(), id, inputs); err != nil {
		respondPortfolioError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, defaultRemainingCycles)
	if err != nil {
		respondPortfolioError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *PortfolioHandler) updateSmartConfig(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req updateSmartConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "frequency is required"})
		return
	}
	if err := h.svc.UpdateSmartConfig(c.Request.Context(), id, portfolio.SmartConfig{
		Enabled:   req.Enabled,
		Frequency: portfolio.Frequency(req.Frequency),
	}); err != nil {
		respondPortfolioError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, defaultRemainingCycles)
	if err != nil {
		respondPortfolioError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *PortfolioHandler) executeRebalance(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req executeRebalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "mode is required"})
		return
	}

	cycles := req.RemainingCycles
	if cycles <= 0 {
		cycles = defaultRemainingCycles
	}
	_, orders, err := h.svc.ExecuteRebalance(c.Request.Context(), id, req.Mode, cycles)
	if err != nil {
		respondPortfolioError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, cycles)
	if err != nil {
		respondPortfolioError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders, "portfolio": summary})
}

func (h *PortfolioHandler) listActivityLogs(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	limit := parsePositiveIntQuery(c, "limit", 20)
	logs, err := h.svc.ListActivityLogs(c.Request.Context(), id, limit)
	if err != nil {
		respondPortfolioError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func respondPortfolioError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, stock.ErrNotFound),
		errors.Is(err, portfolio.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, stock.ErrInvalidPrice),
		errors.Is(err, portfolio.ErrInvalidShares),
		errors.Is(err, portfolio.ErrInvalidWeights),
		errors.Is(err, portfolio.ErrInvalidWallet),
		errors.Is(err, portfolio.ErrInvalidFrequency),
		errors.Is(err, portfolio.ErrInvalidCycles),
		errors.Is(err, portfolio.ErrInsufficientWallet),
		errors.Is(err, portfolio.ErrEmptyPortfolio),
		errors.Is(err, portfolio.ErrInvalidRebalanceMode),
		errors.Is(err, portfolio.ErrSmartDisabled):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func parseIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid portfolio id"})
		return 0, false
	}
	return id, true
}

func parsePositiveIntQuery(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return fallback
	}
	return val
}
