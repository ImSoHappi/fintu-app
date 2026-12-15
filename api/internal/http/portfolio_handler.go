package httpapi

import (
	"net/http"
	"strconv"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/ImSoHappi/fintu-app/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

const defaultRemainingCycles = 4

// PortfolioHandler exposes REST endpoints for portfolio resources.
type PortfolioHandler struct {
	svc *service.PortfolioService
}

// NewPortfolioHandler constructs a PortfolioHandler.
func NewPortfolioHandler(svc *service.PortfolioService) *PortfolioHandler {
	return &PortfolioHandler{svc: svc}
}

// Get handles GET /api/portfolios/:id.
func (h *PortfolioHandler) Get(c *gin.Context) {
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
	c.JSON(http.StatusOK, toPortfolioSummaryDTO(summary))
}

// Update handles PATCH /api/portfolios/:id.
func (h *PortfolioHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req UpdatePortfolioRequest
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
	c.JSON(http.StatusOK, toPortfolioSummaryDTO(summary))
}

// SetAllocations handles PUT /api/portfolios/:id/allocations.
func (h *PortfolioHandler) SetAllocations(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req SetAllocationsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "allocations payload is invalid"})
		return
	}

	inputs := make([]service.AllocationInput, 0, len(req.Allocations))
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
		inputs = append(inputs, service.AllocationInput{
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
	c.JSON(http.StatusOK, toPortfolioSummaryDTO(summary))
}

// UpdateSmartConfig handles PUT /api/portfolios/:id/smart-config.
func (h *PortfolioHandler) UpdateSmartConfig(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req UpdateSmartConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "frequency is required"})
		return
	}

	if err := h.svc.UpdateSmartConfig(c.Request.Context(), id, domain.Frequency(req.Frequency)); err != nil {
		respondError(c, err)
		return
	}

	summary, err := h.svc.GetSummary(c.Request.Context(), id, defaultRemainingCycles)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPortfolioSummaryDTO(summary))
}

// ExecuteRebalance handles POST /api/portfolios/:id/rebalances.
func (h *PortfolioHandler) ExecuteRebalance(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req ExecuteRebalanceRequest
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

	c.JSON(http.StatusOK, RebalanceResponseDTO{
		Orders:    toOrderDTOs(orders),
		Portfolio: toPortfolioSummaryDTO(summary),
	})
}

// ListActivityLogs handles GET /api/portfolios/:id/activity-logs.
func (h *PortfolioHandler) ListActivityLogs(c *gin.Context) {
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
	c.JSON(http.StatusOK, gin.H{"logs": toActivityLogDTOs(logs)})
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
