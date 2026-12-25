package uta

import (
	"context"
	"strconv"
	"time"

	"github.com/UnipayFI/go-bitget/request"
	"github.com/shopspring/decimal"
)

// PlaceOrderService -- POST /api/v3/trade/place-order (UTA trade read & write)
//
// Submits a single order. category, symbol, qty, side and orderType are
// required; price is required for limit orders. The reply data carries the new
// order's identifiers.
//
// Reality stock pairs (rtoken, e.g. rAAPLUSDT) are supported, and venue sets
// their rate limit. VenueInternalMarket orders share the crypto budget of 10
// req/sec/UID. Default-strategy (venue omitted) and VenueLitMarket orders use
// the rtoken budget of 5 req/sec/UID, or 30 req/sec/UID once whitelisted. Their
// preset TP/SL is market-only: tpOrderType and slOrderType accept only market.
// A UID whose terminal orders on one rtoken pair exceed 5,000 in a daily cycle
// with a fill rate below 5% (counting both fully and partially filled orders as
// filled) has limit orders on that pair rejected with code 41121; the
// restriction lifts after a clean cycle (re-evaluated 05:00 UTC+8).
// rtoken orders cannot be modified: cancel and re-place instead. Their routing
// and validity are set with SetVenue and SetRTokenTimeInForce.
type PlaceOrderService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewPlaceOrderService(category Category, symbol string, qty decimal.Decimal, side Side, orderType OrderType) *PlaceOrderService {
	return &PlaceOrderService{c: c, body: map[string]any{
		"category":  string(category),
		"symbol":    symbol,
		"qty":       qty.String(),
		"side":      string(side),
		"orderType": string(orderType),
	}}
}

// SetPrice sets the order price (required for limit orders).
func (s *PlaceOrderService) SetPrice(price decimal.Decimal) *PlaceOrderService {
	s.body["price"] = price.String()
	return s
}

// SetTimeInForce sets the time-in-force policy (defaults to gtc for limit
// orders). Ignored for Reality (rtoken) pairs; see SetRTokenTimeInForce.
func (s *PlaceOrderService) SetTimeInForce(timeInForce TimeInForce) *PlaceOrderService {
	s.body["timeInForce"] = string(timeInForce)
	return s
}

// SetPosSide sets the position side (required for hedge-mode futures).
func (s *PlaceOrderService) SetPosSide(posSide PosSide) *PlaceOrderService {
	s.body["posSide"] = string(posSide)
	return s
}

// SetClientOid sets the client-generated order identifier (1-32 chars).
func (s *PlaceOrderService) SetClientOrderID(clientOid string) *PlaceOrderService {
	s.body["clientOid"] = clientOid
	return s
}

// SetReduceOnly sets the reduce-only flag (defaults to ReduceOnlyNo).
func (s *PlaceOrderService) SetReduceOnly(reduceOnly ReduceOnly) *PlaceOrderService {
	s.body["reduceOnly"] = string(reduceOnly)
	return s
}

// SetStpMode sets the self-trade prevention mode (none, cancel_taker,
// cancel_maker, cancel_both). Between two sub-accounts, STP applies only when
// both orders set stpMode to a value other than none.
func (s *PlaceOrderService) SetStpMode(stpMode string) *PlaceOrderService {
	s.body["stpMode"] = stpMode
	return s
}

// SetPxAmendType sets how an out-of-band limit price is handled: "no" (default)
// rejects the order, "yes" adjusts the price to the best value within the price
// limit range and places it. Limit orders only.
func (s *PlaceOrderService) SetPxAmendType(pxAmendType string) *PlaceOrderService {
	s.body["pxAmendType"] = pxAmendType
	return s
}

// SetMarginMode sets the margin mode (defaults to crossed).
func (s *PlaceOrderService) SetMarginMode(marginMode MarginMode) *PlaceOrderService {
	s.body["marginMode"] = string(marginMode)
	return s
}

// SetAutoBorrow toggles auto-borrowing of the spent coin (defaults to
// AutoBorrowNo). From 2026-12-24, CategorySpot + AutoBorrowYes is rejected;
// place auto-borrow orders with CategoryMargin instead.
func (s *PlaceOrderService) SetAutoBorrow(autoBorrow AutoBorrow) *PlaceOrderService {
	s.body["autoBorrow"] = string(autoBorrow)
	return s
}

// SetTpTriggerBy sets the take-profit trigger price type (market or mark).
func (s *PlaceOrderService) SetTpTriggerBy(tpTriggerBy string) *PlaceOrderService {
	s.body["tpTriggerBy"] = tpTriggerBy
	return s
}

// SetSlTriggerBy sets the stop-loss trigger price type (market or mark).
func (s *PlaceOrderService) SetSlTriggerBy(slTriggerBy string) *PlaceOrderService {
	s.body["slTriggerBy"] = slTriggerBy
	return s
}

// SetTakeProfit sets the preset take-profit trigger price.
func (s *PlaceOrderService) SetTakeProfit(takeProfit decimal.Decimal) *PlaceOrderService {
	s.body["takeProfit"] = takeProfit.String()
	return s
}

// SetStopLoss sets the preset stop-loss trigger price.
func (s *PlaceOrderService) SetStopLoss(stopLoss decimal.Decimal) *PlaceOrderService {
	s.body["stopLoss"] = stopLoss.String()
	return s
}

// SetTpOrderType sets the take-profit order type (limit or market). Reality
// (rtoken) pairs currently accept only market.
func (s *PlaceOrderService) SetTpOrderType(tpOrderType OrderType) *PlaceOrderService {
	s.body["tpOrderType"] = string(tpOrderType)
	return s
}

// SetSlOrderType sets the stop-loss order type (limit or market). Reality
// (rtoken) pairs currently accept only market.
func (s *PlaceOrderService) SetSlOrderType(slOrderType OrderType) *PlaceOrderService {
	s.body["slOrderType"] = string(slOrderType)
	return s
}

// SetTpLimitPrice sets the take-profit execution price for limit orders.
func (s *PlaceOrderService) SetTpLimitPrice(tpLimitPrice decimal.Decimal) *PlaceOrderService {
	s.body["tpLimitPrice"] = tpLimitPrice.String()
	return s
}

// SetSlLimitPrice sets the stop-loss execution price for limit orders.
func (s *PlaceOrderService) SetSlLimitPrice(slLimitPrice decimal.Decimal) *PlaceOrderService {
	s.body["slLimitPrice"] = slLimitPrice.String()
	return s
}

// SetVenue sets the order routing strategy: VenueInternalMarket or
// VenueLitMarket. If it is not set, the default strategy applies. Only
// effective for Reality (rtoken) pairs.
func (s *PlaceOrderService) SetVenue(venue Venue) *PlaceOrderService {
	s.body["venue"] = string(venue)
	return s
}

// SetRTokenTimeInForce sets the order validity (defaults to
// RTokenTimeInForceGTD). Only effective for Reality (rtoken) pairs.
func (s *PlaceOrderService) SetRTokenTimeInForce(rTokenTimeInForce RTokenTimeInForce) *PlaceOrderService {
	s.body["rTokenTimeInForce"] = string(rTokenTimeInForce)
	return s
}

// SetBBOLevel sets the best-bid/offer price level. Limit orders only; ignored
// for market orders.
func (s *PlaceOrderService) SetBBOLevel(bboLevel BBOLevel) *PlaceOrderService {
	s.body["bboLevel"] = string(bboLevel)
	return s
}

// SetSlippageTolerance caps a market order's slippage as a fraction in
// [0.001, 0.05] with up to 3 decimals (defaults to 0.02, i.e. 2%). Market
// orders only.
func (s *PlaceOrderService) SetSlippageTolerance(slippageTolerance decimal.Decimal) *PlaceOrderService {
	s.body["slippageTolerance"] = slippageTolerance.String()
	return s
}

// SetRequestTime sets the client request time, the origin ReceiveWindow is
// measured from.
func (s *PlaceOrderService) SetRequestTime(t time.Time) *PlaceOrderService {
	s.body["requestTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetReceiveWindow sets the order's validity window in ms ([10, 60000]): an
// order the matching engine receives after requestTime + receiveWindow is
// cancelled instead of placed. Only takes effect together with SetRequestTime.
func (s *PlaceOrderService) SetReceiveWindow(ms int64) *PlaceOrderService {
	s.body["receiveWindow"] = strconv.FormatInt(ms, 10)
	return s
}

func (s *PlaceOrderService) Do(ctx context.Context) (*OrderRef, error) {
	req := request.Post(ctx, s.c, "/api/v3/trade/place-order", s.body).WithSign()
	return request.Do[OrderRef](req)
}

// OrderRef identifies a single order by its exchange and client identifiers. It
// is the reply shape for place/modify/cancel single-order operations.
type OrderRef struct {
	OrderID       string `json:"orderId"`
	ClientOrderID string `json:"clientOid"`
}

// ModifyOrderService -- POST /api/v3/trade/modify-order (UTA trade read & write)
//
// Amends an open order's quantity and/or price. Identify the order by orderId
// or clientOid (orderId wins if both are set); at least one of qty or price
// must be provided. From 2026-09-30 symbol and category become required.
// Reality (rtoken) orders cannot be modified: cancel and re-place instead.
type ModifyOrderService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewModifyOrderService() *ModifyOrderService {
	return &ModifyOrderService{c: c, body: map[string]any{}}
}

// SetOrderId sets the order identifier (orderId or clientOid is required).
func (s *ModifyOrderService) SetOrderID(orderId string) *ModifyOrderService {
	s.body["orderId"] = orderId
	return s
}

// SetClientOid sets the client order identifier (orderId or clientOid is required).
func (s *ModifyOrderService) SetClientOrderID(clientOid string) *ModifyOrderService {
	s.body["clientOid"] = clientOid
	return s
}

// SetRequestID sets a custom request ID identifying this modify request (max 32
// characters, no special characters; uniqueness is not validated). It is echoed
// back on the private order channel, not in this reply.
func (s *ModifyOrderService) SetRequestID(requestId string) *ModifyOrderService {
	s.body["requestId"] = requestId
	return s
}

// SetQty sets the new order quantity (qty or price is required).
func (s *ModifyOrderService) SetQty(qty decimal.Decimal) *ModifyOrderService {
	s.body["qty"] = qty.String()
	return s
}

// SetPrice sets the new order price (qty or price is required).
func (s *ModifyOrderService) SetPrice(price decimal.Decimal) *ModifyOrderService {
	s.body["price"] = price.String()
	return s
}

// SetAutoCancel sets whether the original order is canceled when the
// modification fails ("yes" to cancel, "no" not to cancel; defaults to "no").
func (s *ModifyOrderService) SetAutoCancel(autoCancel string) *ModifyOrderService {
	s.body["autoCancel"] = autoCancel
	return s
}

// SetPxAmendType sets how an out-of-band limit price is handled: "no" (default)
// rejects the modification, "yes" adjusts the price to the best value within
// the price limit range. Limit orders only.
func (s *ModifyOrderService) SetPxAmendType(pxAmendType string) *ModifyOrderService {
	s.body["pxAmendType"] = pxAmendType
	return s
}

// SetSymbol sets the symbol name (e.g. BTCUSDT).
func (s *ModifyOrderService) SetSymbol(symbol string) *ModifyOrderService {
	s.body["symbol"] = symbol
	return s
}

// SetCategory sets the product category.
func (s *ModifyOrderService) SetCategory(category Category) *ModifyOrderService {
	s.body["category"] = string(category)
	return s
}

// SetTakeProfit sets the preset take-profit trigger price (pass "0" to cancel).
func (s *ModifyOrderService) SetTakeProfit(takeProfit decimal.Decimal) *ModifyOrderService {
	s.body["takeProfit"] = takeProfit.String()
	return s
}

// SetStopLoss sets the preset stop-loss trigger price (pass "0" to cancel).
func (s *ModifyOrderService) SetStopLoss(stopLoss decimal.Decimal) *ModifyOrderService {
	s.body["stopLoss"] = stopLoss.String()
	return s
}

// SetTpTriggerBy sets the take-profit trigger price type (market or mark).
func (s *ModifyOrderService) SetTpTriggerBy(tpTriggerBy string) *ModifyOrderService {
	s.body["tpTriggerBy"] = tpTriggerBy
	return s
}

// SetSlTriggerBy sets the stop-loss trigger price type (market or mark).
func (s *ModifyOrderService) SetSlTriggerBy(slTriggerBy string) *ModifyOrderService {
	s.body["slTriggerBy"] = slTriggerBy
	return s
}

// SetTpOrderType sets the take-profit order type (limit or market).
func (s *ModifyOrderService) SetTpOrderType(tpOrderType OrderType) *ModifyOrderService {
	s.body["tpOrderType"] = string(tpOrderType)
	return s
}

// SetSlOrderType sets the stop-loss order type (limit or market).
func (s *ModifyOrderService) SetSlOrderType(slOrderType OrderType) *ModifyOrderService {
	s.body["slOrderType"] = string(slOrderType)
	return s
}

// SetTpLimitPrice sets the take-profit execution price for limit orders.
func (s *ModifyOrderService) SetTpLimitPrice(tpLimitPrice decimal.Decimal) *ModifyOrderService {
	s.body["tpLimitPrice"] = tpLimitPrice.String()
	return s
}

// SetSlLimitPrice sets the stop-loss execution price for limit orders.
func (s *ModifyOrderService) SetSlLimitPrice(slLimitPrice decimal.Decimal) *ModifyOrderService {
	s.body["slLimitPrice"] = slLimitPrice.String()
	return s
}

func (s *ModifyOrderService) Do(ctx context.Context) (*OrderRef, error) {
	req := request.Post(ctx, s.c, "/api/v3/trade/modify-order", s.body).WithSign()
	return request.Do[OrderRef](req)
}

// CancelOrderService -- POST /api/v3/trade/cancel-order (UTA trade read & write)
//
// Cancels a single open order. Identify the order by orderId or clientOid
// (orderId wins if both are set).
//
// Reality stock pairs (rtoken, e.g. rAAPLUSDT) are supported and share the
// crypto rate limit of 10 req/sec/UID.
type CancelOrderService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewCancelOrderService() *CancelOrderService {
	return &CancelOrderService{c: c, body: map[string]any{}}
}

// SetOrderId sets the order identifier (orderId or clientOid is required).
func (s *CancelOrderService) SetOrderID(orderId string) *CancelOrderService {
	s.body["orderId"] = orderId
	return s
}

// SetClientOid sets the client order identifier (orderId or clientOid is required).
func (s *CancelOrderService) SetClientOrderID(clientOid string) *CancelOrderService {
	s.body["clientOid"] = clientOid
	return s
}

// SetCategory sets the product category. From 2026-12-24, pass CategoryMargin
// for auto-borrow orders.
func (s *CancelOrderService) SetCategory(category Category) *CancelOrderService {
	s.body["category"] = string(category)
	return s
}

func (s *CancelOrderService) Do(ctx context.Context) (*OrderRef, error) {
	req := request.Post(ctx, s.c, "/api/v3/trade/cancel-order", s.body).WithSign()
	return request.Do[OrderRef](req)
}

// CancelSymbolOrderService -- POST /api/v3/trade/cancel-symbol-order (UTA trade read & write)
//
// Cancels all open orders in a category, optionally limited to a single symbol.
// The reply lists each attempted cancellation with its per-order result code.
type CancelSymbolOrderService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewCancelSymbolOrderService(category Category) *CancelSymbolOrderService {
	return &CancelSymbolOrderService{c: c, body: map[string]any{
		"category": string(category),
	}}
}

// SetSymbol limits the cancellation to a single trading pair (e.g. BTCUSDT).
// When omitted, all pending orders in the category are cancelled.
func (s *CancelSymbolOrderService) SetSymbol(symbol string) *CancelSymbolOrderService {
	s.body["symbol"] = symbol
	return s
}

func (s *CancelSymbolOrderService) Do(ctx context.Context) (*CancelSymbolOrderResult, error) {
	req := request.Post(ctx, s.c, "/api/v3/trade/cancel-symbol-order", s.body).WithSign()
	return request.Do[CancelSymbolOrderResult](req)
}

// CancelSymbolOrderResult wraps the per-order cancellation results.
type CancelSymbolOrderResult struct {
	List []CancelResult `json:"list"`
}

// CancelResult is the outcome of cancelling a single order in a batch.
type CancelResult struct {
	OrderID       string `json:"orderId"`
	ClientOrderID string `json:"clientOid"`
	Code          string `json:"code"`
	Msg           string `json:"msg"`
}

// CountDownCancelAllService -- POST /api/v3/trade/countdown-cancel-all (UTA trade read & write)
//
// Arms a dead-man's-switch: if no further countdown request arrives within the
// reconnect window, all open orders are cancelled. countdown is the window in
// seconds (positive integer in [5, 60]); set 0 to disable. The reply data is
// the literal string "success".
type CountDownCancelAllService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewCountDownCancelAllService(countdown string) *CountDownCancelAllService {
	return &CountDownCancelAllService{c: c, body: map[string]any{
		"countdown": countdown,
	}}
}

func (s *CountDownCancelAllService) Do(ctx context.Context) (*string, error) {
	req := request.Post(ctx, s.c, "/api/v3/trade/countdown-cancel-all", s.body).WithSign()
	return request.Do[string](req)
}
