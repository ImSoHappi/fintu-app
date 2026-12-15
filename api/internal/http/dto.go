package httpapi

// UpdatePriceRequest updates a stock's latest available price.
type UpdatePriceRequest struct {
	Price string `json:"price" binding:"required"`
}

// UpdatePortfolioRequest updates mutable portfolio attributes.
type UpdatePortfolioRequest struct {
	WalletBalance string `json:"walletBalance" binding:"required"`
}

// AllocationItemRequest represents a single stock target weight and holding.
type AllocationItemRequest struct {
	Symbol       string `json:"symbol" binding:"required"`
	Shares       string `json:"shares" binding:"required"`
	TargetWeight string `json:"targetWeight" binding:"required"`
}

// SetAllocationsRequest replaces target allocations for a portfolio.
type SetAllocationsRequest struct {
	Allocations []AllocationItemRequest `json:"allocations" binding:"required"`
}

// UpdateSmartConfigRequest updates the Smart Rebalance schedule frequency.
type UpdateSmartConfigRequest struct {
	Frequency string `json:"frequency" binding:"required"`
}

// ExecuteRebalanceRequest triggers either a full or smart rebalance.
type ExecuteRebalanceRequest struct {
	Mode            string `json:"mode" binding:"required"`
	RemainingCycles int    `json:"remainingCycles"`
}
