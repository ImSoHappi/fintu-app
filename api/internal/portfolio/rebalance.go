package portfolio

import (
	"fmt"

	"github.com/shopspring/decimal"
)

var minOrderThreshold = decimal.NewFromFloat(0.01)

// CalculateRebalance computes BUY, SELL, and HOLD orders to align every holding
// with its target allocation weight.
func CalculateRebalance(p *Portfolio) ([]Order, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}

	totalValue := p.TotalValue()
	orders := make([]Order, 0, len(p.Allocations))

	if totalValue.IsZero() {
		for _, alloc := range p.Allocations {
			orders = append(orders, Order{
				Symbol: alloc.Stock.Symbol,
				Action: ActionHold,
				Amount: decimal.Zero.Round(MoneyScale),
				Shares: decimal.Zero.Round(ShareScale),
			})
		}
		return orders, nil
	}

	for _, alloc := range p.Allocations {
		targetValue := totalValue.Mul(alloc.TargetWeight)
		delta := targetValue.Sub(alloc.MarketValue())
		absDelta := delta.Abs()

		if absDelta.LessThan(minOrderThreshold) {
			orders = append(orders, Order{
				Symbol: alloc.Stock.Symbol,
				Action: ActionHold,
				Amount: decimal.Zero.Round(MoneyScale),
				Shares: decimal.Zero.Round(ShareScale),
			})
			continue
		}

		action := ActionBuy
		if delta.IsNegative() {
			action = ActionSell
		}

		orders = append(orders, Order{
			Symbol: alloc.Stock.Symbol,
			Action: action,
			Amount: absDelta.Round(MoneyScale),
			Shares: absDelta.Div(alloc.Stock.Price).Round(ShareScale),
		})
	}

	return orders, nil
}

// CalculateSmartRebalance computes buy-only orders for a single recurring cycle.
// It splits wallet cash across remaining cycles in the month and routes 100% of
// the cycle budget to underweight stocks first, guaranteeing zero SELL orders.
func CalculateSmartRebalance(p *Portfolio, remainingCycles int) ([]Order, decimal.Decimal, error) {
	if err := p.Validate(); err != nil {
		return nil, decimal.Zero, err
	}
	if remainingCycles < 1 {
		return nil, decimal.Zero, ErrInvalidCycles
	}
	if !p.WalletBalance.GreaterThan(decimal.Zero) {
		return nil, decimal.Zero, ErrInsufficientWallet
	}

	cycleCash := p.WalletBalance.Div(decimal.NewFromInt(int64(remainingCycles))).Round(MoneyScale)
	if !cycleCash.GreaterThan(decimal.Zero) {
		return nil, decimal.Zero, ErrInsufficientWallet
	}

	postTotal := p.TotalValue().Add(cycleCash)
	deficits := make([]decimal.Decimal, len(p.Allocations))
	totalDeficit := decimal.Zero

	for i, alloc := range p.Allocations {
		postTarget := postTotal.Mul(alloc.TargetWeight)
		deficit := postTarget.Sub(alloc.MarketValue())
		if deficit.GreaterThan(decimal.Zero) {
			deficits[i] = deficit
			totalDeficit = totalDeficit.Add(deficit)
		}
	}

	orders := buildSmartOrders(p.Allocations, deficits, totalDeficit, cycleCash)
	newWallet := p.WalletBalance.Sub(cycleCash).Round(MoneyScale)
	return orders, newWallet, nil
}

func buildSmartOrders(
	allocations []Allocation,
	deficits []decimal.Decimal,
	totalDeficit decimal.Decimal,
	cycleCash decimal.Decimal,
) []Order {
	orders := make([]Order, len(allocations))
	allocatedSum := decimal.Zero
	largestIdx := 0

	for i, alloc := range allocations {
		ratio := alloc.TargetWeight
		if totalDeficit.GreaterThan(decimal.Zero) {
			ratio = deficits[i].Div(totalDeficit)
		}

		amount := cycleCash.Mul(ratio).Round(MoneyScale)
		allocatedSum = allocatedSum.Add(amount)
		if amount.GreaterThan(orders[largestIdx].Amount) {
			largestIdx = i
		}

		action := ActionHold
		shares := decimal.Zero.Round(ShareScale)
		if amount.GreaterThan(decimal.Zero) {
			action = ActionBuy
			shares = amount.Div(alloc.Stock.Price).Round(ShareScale)
		}

		orders[i] = Order{
			Symbol: alloc.Stock.Symbol,
			Action: action,
			Amount: amount,
			Shares: shares,
		}
	}

	// Absorb any 1-cent rounding residual into the largest buy order so total deployed == cycleCash.
	residual := cycleCash.Sub(allocatedSum)
	if !residual.IsZero() {
		orders[largestIdx].Amount = orders[largestIdx].Amount.Add(residual).Round(MoneyScale)
		if orders[largestIdx].Amount.GreaterThan(decimal.Zero) {
			orders[largestIdx].Action = ActionBuy
			orders[largestIdx].Shares = orders[largestIdx].Amount.Div(allocations[largestIdx].Stock.Price).Round(ShareScale)
		}
	}

	return orders
}

// ApplyOrders mutates portfolio share holdings according to executed BUY/SELL orders.
func ApplyOrders(p *Portfolio, orders []Order) error {
	orderMap := make(map[string]Order, len(orders))
	for _, o := range orders {
		orderMap[o.Symbol] = o
	}

	for i := range p.Allocations {
		alloc := &p.Allocations[i]
		order, ok := orderMap[alloc.Stock.Symbol]
		if !ok || order.Action == ActionHold {
			continue
		}

		switch order.Action {
		case ActionBuy:
			alloc.Shares = alloc.Shares.Add(order.Shares).Round(ShareScale)
		case ActionSell:
			next := alloc.Shares.Sub(order.Shares).Round(ShareScale)
			if next.IsNegative() {
				if next.Abs().LessThanOrEqual(decimal.NewFromFloat(0.000002)) {
					next = decimal.Zero
				} else {
					return fmt.Errorf("%w: cannot sell %s shares of %s", ErrInvalidShares, order.Shares, alloc.Stock.Symbol)
				}
			}
			alloc.Shares = next
		}
	}

	return nil
}
