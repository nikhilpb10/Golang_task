package main

import (
	"fmt"
)

type Order interface {
	Execute() error
}

type MarketOrder struct {
	Symbol   string
	Quantity int
}

type LimitOrder struct {
	Symbol      string
	Quantity    int
	LimitPrice  float64
	MarketPrice float64
}

func (marketOrder MarketOrder) Execute() error {
	fmt.Printf("Processing Market Order: Buying %d %s at Market Price\n", marketOrder.Quantity, marketOrder.Symbol)
	return nil
}

func (limitorder LimitOrder) Execute() error {
	if limitorder.LimitPrice < limitorder.MarketPrice {
		return fmt.Errorf("limit price ₹%.2f is below market price ₹%.2f for %s", limitorder.LimitPrice, limitorder.MarketPrice, limitorder.Symbol)
	}
	fmt.Printf("Processing Limit Order: Buying %d %s at ₹%.2f\n", limitorder.Quantity, limitorder.Symbol, limitorder.LimitPrice)
	return nil
}

func ProcessOrder(order Order) {
	err := order.Execute()
	if err != nil {
		fmt.Println(" Order execution failed:", err)
	}
}

func main() {
	marketOrder := MarketOrder{Symbol: "INFY", Quantity: 50}
	limitOrderGood := LimitOrder{Symbol: "AAPL", Quantity: 100, LimitPrice: 174.25, MarketPrice: 170.00}
	limitOrderError := LimitOrder{Symbol: "TSLA", Quantity: 100, LimitPrice: 150.00, MarketPrice: 200.00}

	ProcessOrder(marketOrder)
	ProcessOrder(limitOrderGood)
	ProcessOrder(limitOrderError)
}
