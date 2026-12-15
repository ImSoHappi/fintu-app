package portfolio

import (
	"errors"
	"net/http"
	"strconv"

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
	Frequency string `json:"frequency" binding:"required"`
}

type executeRebalanceRequest struct {
	Mode            string `json:"mode" binding:"required"`
	RemainingCycles int    `json:"remainingCycles"`
}

// Handler exposes HTTP endpoints for portfolio resources.
type Handler struct {
	svc *Service
}

// NewHandler constructs a portfolio Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts portfolio routes under the provided router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/portfolios/:id", h.get)
	rg.PATCH("/portfolios/:id", h.update)
	rg.PUT("/portfolios/:id/allocations", h.setAllocations)
	rg.PUT("/portfolios/:id/smart-config", h.updateSmartConfig)
	rg.POST("/portfolios/:id/rebalances", h.executeRebalance)
	rg.GET("/portfolios/:id/activity-logs", h.listActivityLogs)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	cycles := parsePositiveIntQuery(c, "remainingCycles", defaultRemainingCycles)
	summary, err := h.svc.GetSummary(c.Request.Context(), id, cycles)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *Handler) update(c *gin.Context) {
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
		respondError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, defaultRemainingCycles)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *Handler) setAllocations(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req setAllocationsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "allocations payload is invalid"})
		return
	}

	inputs := make([]AllocationInput, 0, len(req.Allocations))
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
		inputs = append(inputs, AllocationInput{
			Symbol:       item.Symbol,
			Shares:       shares,
			TargetWeight: weight,
		})
	}

	if _, err := h.svc.SetAllocations(c.Request.Context(), id, inputs); err != nil {
		respondError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, defaultRemainingCycles)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *Handler) updateSmartConfig(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req updateSmartConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "frequency is required"})
		return
	}
	if err := h.svc.UpdateSmartConfig(c.Request.Context(), id, Frequency(req.Frequency)); err != nil {
		respondError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, defaultRemainingCycles)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *Handler) executeRebalance(c *gin.Context) {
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
		respondError(c, err)
		return
	}
	summary, err := h.svc.GetSummary(c.Request.Context(), id, cycles)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders, "portfolio": summary})
}

func (h *Handler) listActivityLogs(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	limit := parsePositiveIntQuery(c, "limit", 20)
	logs, err := h.svc.ListActivityLogs(c.Request.Context(), id, limit)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, stock.ErrNotFound),
		errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, stock.ErrInvalidPrice),
		errors.Is(err, ErrInvalidShares),
		errors.Is(err, ErrInvalidWeights),
		errors.Is(err, ErrInvalidWallet),
		errors.Is(err, ErrInvalidFrequency),
		errors.Is(err, ErrInvalidCycles),
		errors.Is(err, ErrInsufficientWallet),
		errors.Is(err, ErrEmptyPortfolio),
		errors.Is(err, ErrInvalidRebalanceMode):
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
