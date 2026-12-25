package uta

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/UnipayFI/go-bitget/request"
	"github.com/shopspring/decimal"
)

// wsCategory converts the REST uppercase Category (e.g. "SPOT") to the
// lowercase form the WebSocket trade ops require (e.g. "spot").
func wsCategory(category Category) string {
	return strings.ToLower(string(category))
}

// UTATradeConn is a persistent, logged-in WebSocket connection for placing,
// modifying and cancelling orders over the stream (a low-latency alternative to
// the REST trade endpoints). Obtain one with UTAWebSocketClient.DialTrade and
// Close it when done.
type UTATradeConn struct {
	*request.WsTradeConn
}

// DialTrade opens and logs in a WebSocket trade connection. Requires
// WithWebSocketAuth credentials.
func (c *UTAWebSocketClient) DialTrade(ctx context.Context) (*UTATradeConn, error) {
	conn, err := request.DialWsTrade(ctx, c)
	if err != nil {
		return nil, err
	}
	return &UTATradeConn{conn}, nil
}

// WsOrderAck acknowledges a WebSocket order op. Code/Msg are only set per-item
// on batch failures.
type WsOrderAck struct {
	Symbol        string    `json:"symbol"`
	OrderID       string    `json:"orderId"`
	ClientOrderID string    `json:"clientOid"`
	CTime         time.Time `json:"cTime,format:unixmilli"`
	Code          string    `json:"code"`
	Msg           string    `json:"msg"`
	// ReceiveTime and PushTime are the gateway's receive and push times for
	// this op, in microseconds — subtract them to measure gateway latency.
	ReceiveTime time.Time `json:"receiveTime,format:unixmicro"`
	PushTime    time.Time `json:"pushTime,format:unixmicro"`
}

// WsNewOrder describes an order to place over the stream. Price is a pointer so
// it is omitted for market orders.
type WsNewOrder struct {
	Symbol        string           `json:"symbol"`
	Side          Side             `json:"side"`
	OrderType     OrderType        `json:"orderType"`
	Qty           decimal.Decimal  `json:"qty"`
	Price         *decimal.Decimal `json:"price,omitempty"`
	TimeInForce   TimeInForce      `json:"timeInForce,omitempty"`
	ClientOrderID string           `json:"clientOid,omitempty"`
	PosSide       PosSide          `json:"posSide,omitempty"`
	ReduceOnly    ReduceOnly       `json:"reduceOnly,omitempty"`
	MarginMode    MarginMode       `json:"marginMode,omitempty"`
	// StpMode sets the self-trade prevention mode (none, cancel_taker,
	// cancel_maker, cancel_both). Between two sub-accounts, STP applies only
	// when both orders set stpMode to a value other than none.
	StpMode string `json:"stpMode,omitempty"`
	// PxAmendType is "no" (default: reject an out-of-band limit price) or "yes"
	// (adjust it to the best value within the price limit range).
	PxAmendType string `json:"pxAmendType,omitempty"`
	// AutoBorrow enables auto-borrowing of the spent coin. From 2026-12-24,
	// CategorySpot + AutoBorrowYes is rejected; place auto-borrow orders with
	// CategoryMargin instead.
	AutoBorrow AutoBorrow `json:"autoBorrow,omitempty"`
	// Venue (VenueInternalMarket or VenueLitMarket; omit it for the default
	// strategy) and RTokenTimeInForce (default RTokenTimeInForceGTD) set a
	// Reality (rtoken) order's routing and validity. They have no effect on
	// other pairs. batch-place-order does not accept rtoken pairs.
	Venue             Venue             `json:"venue,omitempty"`
	RTokenTimeInForce RTokenTimeInForce `json:"rTokenTimeInForce,omitempty"`
	// BBOLevel prices a limit order off the best bid/offer (ignored for market
	// orders). SlippageTolerance caps a market order's slippage as a fraction in
	// [0.01, 0.05] with up to 2 decimals (default 0.02, i.e. 2%). Both are
	// documented for place-order only, not batch-place-order.
	BBOLevel          BBOLevel         `json:"bboLevel,omitempty"`
	SlippageTolerance *decimal.Decimal `json:"slippageTolerance,omitempty"`
	// ReceiveWindow is the order's validity window in ms ([10, 60000]); the
	// order is cancelled (cancelReason "cancel_receiveWindow") if the window
	// elapses before the gateway processes it. Only takes effect together with
	// RequestTime.
	ReceiveWindow string `json:"receiveWindow,omitempty"`
	// RequestTime is the client-side request timestamp in ms, the origin the
	// ReceiveWindow is measured from.
	RequestTime string `json:"requestTime,omitempty"`
}

// WsModifyOrder amends an open order. Identify it by OrderID or ClientOid.
// From 2026-09-30 Symbol (and the request's category) become required.
type WsModifyOrder struct {
	Symbol        string `json:"symbol,omitempty"`
	OrderID       string `json:"orderId,omitempty"`
	ClientOrderID string `json:"clientOid,omitempty"`
	// RequestID is a custom request ID identifying this modification (max 32
	// characters, no special characters). It is echoed back on the private order
	// channel, not in the acknowledgement.
	RequestID string           `json:"requestId,omitempty"`
	Qty       *decimal.Decimal `json:"qty,omitempty"`
	Price     *decimal.Decimal `json:"price,omitempty"`
	// PxAmendType is "no" (default: reject an out-of-band limit price) or "yes"
	// (adjust it to the best value within the price limit range).
	PxAmendType string `json:"pxAmendType,omitempty"`
}

// WsCancelOrder identifies an order to cancel by OrderID or ClientOid.
type WsCancelOrder struct {
	Symbol        string `json:"symbol,omitempty"`
	OrderID       string `json:"orderId,omitempty"`
	ClientOrderID string `json:"clientOid,omitempty"`
}

// PlaceOrder places a single order over the stream. Reality stock pairs (rtoken,
// e.g. rAAPLUSDT) are supported, and venue sets their rate limit.
// VenueInternalMarket orders share the crypto budget of 10 req/sec/UID.
// Default-strategy (venue omitted) and VenueLitMarket orders use the rtoken
// budget of 5 req/sec/UID, or 30 req/sec/UID once whitelisted. Their preset
// TP/SL is market-only: tpOrderType and slOrderType accept only market. rtoken
// orders cannot be modified: cancel and re-place instead.
func (t *UTATradeConn) PlaceOrder(ctx context.Context, category Category, order WsNewOrder) (*WsOrderAck, error) {
	return t.single(ctx, category, "place-order", order)
}

// BatchPlaceOrders places up to 20 same-category orders in one frame.
func (t *UTATradeConn) BatchPlaceOrders(ctx context.Context, category Category, orders []WsNewOrder) ([]WsOrderAck, error) {
	args := make([]any, len(orders))
	for i, o := range orders {
		args[i] = o
	}
	return t.batch(ctx, category, "batch-place-order", args)
}

// ModifyOrder amends a single open order.
func (t *UTATradeConn) ModifyOrder(ctx context.Context, category Category, modify WsModifyOrder) (*WsOrderAck, error) {
	return t.single(ctx, category, "modify-order", modify)
}

// BatchModifyOrders amends up to 20 same-category orders in one frame.
func (t *UTATradeConn) BatchModifyOrders(ctx context.Context, category Category, modifies []WsModifyOrder) ([]WsOrderAck, error) {
	args := make([]any, len(modifies))
	for i, m := range modifies {
		args[i] = m
	}
	return t.batch(ctx, category, "batch-modify-order", args)
}

// CancelOrder cancels a single order. Reality stock pairs (rtoken, e.g.
// rAAPLUSDT) are supported and share the crypto rate limit. From 2026-12-24,
// pass CategoryMargin for auto-borrow orders.
func (t *UTATradeConn) CancelOrder(ctx context.Context, category Category, cancel WsCancelOrder) (*WsOrderAck, error) {
	return t.single(ctx, category, "cancel-order", cancel)
}

// BatchCancelOrders cancels up to 20 same-category orders in one frame.
func (t *UTATradeConn) BatchCancelOrders(ctx context.Context, category Category, cancels []WsCancelOrder) ([]WsOrderAck, error) {
	args := make([]any, len(cancels))
	for i, c := range cancels {
		args[i] = c
	}
	return t.batch(ctx, category, "batch-cancel-order", args)
}

func (t *UTATradeConn) single(ctx context.Context, category Category, topic string, arg any) (*WsOrderAck, error) {
	resp, err := request.WsTradeCall[[]WsOrderAck](ctx, t.WsTradeConn, "trade", wsCategory(category), topic, []any{arg})
	if err != nil {
		return nil, err
	}
	if len(resp.Args) == 0 {
		return nil, fmt.Errorf("ws %s: empty acknowledgement", topic)
	}
	return &resp.Args[0], nil
}

func (t *UTATradeConn) batch(ctx context.Context, category Category, topic string, args []any) ([]WsOrderAck, error) {
	resp, err := request.WsTradeCall[[]WsOrderAck](ctx, t.WsTradeConn, "trade", wsCategory(category), topic, args)
	if err != nil {
		return nil, err
	}
	return resp.Args, nil
}
