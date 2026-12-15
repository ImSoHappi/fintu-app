package httpapi

import (
	"net/http"

	"github.com/ImSoHappi/fintu-app/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// StockHandler exposes REST endpoints for the stock catalog resource.
type StockHandler struct {
	svc *service.StockService
}

// NewStockHandler constructs a StockHandler.
func NewStockHandler(svc *service.StockService) *StockHandler {
	return &StockHandler{svc: svc}
}

// List handles GET /api/stocks.
func (h *StockHandler) List(c *gin.Context) {
	stocks, err := h.svc.List(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}

	out := make([]StockDTO, 0, len(stocks))
	for _, s := range stocks {
		out = append(out, toStockDTO(s))
	}
	c.JSON(http.StatusOK, gin.H{"stocks": out})
}

// UpdatePrice handles PATCH /api/stocks/:symbol.
func (h *StockHandler) UpdatePrice(c *gin.Context) {
	var req UpdatePriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price is required"})
		return
	}

	price, err := decimal.NewFromString(req.Price)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid decimal price"})
		return
	}

	stock, err := h.svc.UpdatePrice(c.Request.Context(), c.Param("symbol"), price)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toStockDTO(*stock))
}
