package core

const (
	Price_scale           = 10_000
	PriceFractionDecimals = 4 // we can tune this if we need to deal with higher percision stocks
)

const (
	OrderSideBuy OrderSide = iota
	OrderSideSell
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
	// an order can create many matches, for example 3 seller puts 3 selling orders 100, 100, and 50 , and one buyer want to buy with number of shares = their totals which is 250, so we have 3 OrderMatchId records.
	OrderMatchId uint64
	// 1 byte is enough for two values. Inside a struct, the compiler may add
	// padding after it to align the next field, so group small fields together.
	OrderSide uint8
)
