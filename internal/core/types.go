package core

import (
	"bytes"
	"fmt"
)

const (
	Price_scale           = 10_000
	PriceFractionDecimals = 4 // we can tune this if we need to deal with higher percision stocks
)

const (
	OrderSideBuy OrderSide = iota
	OrderSideSell
)

const (
	LimitOrder     OrderType = iota // buy/sell on this price or better
	MarketOrder                     // buy/sell now (must fill)
	StopLossOrder                   // when a price hits x, send a market order to stop the loss
	StopLimitOrder                  // when a price hits x, send a limit order at y (might not fill)
	IcebergOrder                    // when a trader want to sell large number of shares but to avoid moving the market we show fraction by fraction of what he asked, for ex, he wants to sell 10000, we offer 100 at a time
	PostOnlyOrder
)

const (
	GTC OrderTimeInForce = iota // rests until filled or canceled
	Day                         // rests until market close
	IOC                         // Immediate-Or-Cancel buy/sell at this price and cancel the rest
	FOK                         // Fill-Or-Kill  buy/sell at this price or reject the whole order
)

const (
	NEW OrderStatus = iota
	ACCEPTED
	CANCELLED
	FILLED
	PARTIALLY_FILLED
)

type (
	Price          int64
	SharesQty      uint32 // we cannot buy negative number of shares !
	OrderId        uint64
	SequenceNumber uint64 // to handle conccurent orders preparing them for the matching engine
	// we have 2 types of timestamps in our system :
	/*
		• wall-clock which used from the time.Now().unixNano() ––> from OS, used for reporting and logs and metrics, but has a flaw which it can Jump forward or backward because OS sometimes sync the clock of the server, also used for heartbeat if we need to know about how much from i heared from this client.
		• logical-clock which is used for storing orders, it is a monotonically increasing started from 1, 2, ... to ensure fairness and we can know from it that event A happens before B and we can use it to replay events incase of failure.
	*/
	Timestamp     uint64
	ParticipantId uint32
	// an order can create many matches, for example 3 sellers puts 3 selling orders 100, 100, and 50 , and one buyer want to buy with number of shares = their totals which is 250, so we have 3 OrderMatchId records.
	OrderMatchId uint64
	// 1 byte is enough for two values. Inside a struct, the compiler may add
	// padding after it to align the next field, so group small fields together.
	OrderSide        uint8
	OrderType        uint8
	OrderTimeInForce uint8
	OrderStatus      uint8
	Symbol           [8]byte
)

// "AAPL" → [A A P L 0 0 0 0]
func StockShareStrToSymbol(name string) (Symbol, error) {
	symbol := Symbol{}

	if len(name) == 0 || len(name) > len(symbol) {
		return symbol, fmt.Errorf("invalid symbol %q: must be 1-8 chars", name)
	}

	copy(symbol[:], name)

	return symbol, nil
}

// "AAPL\x00\x00\x00\x00" → "AAPL"
// so we have to remove the padding
func SymbolToStockShareStr(symbol Symbol) string {
	// find the first zero (the first padding byte, which means the byte after the real name of the stock ends)
	n := bytes.IndexByte(symbol[:], 0)
	// if n = -1 it means no zeros and the symbol is all filled = [A A P L X A D L] so we copy all of the symbol inside the string
	if n == -1 {
		n = len(symbol)
	}
	return string(symbol[:n])
}
