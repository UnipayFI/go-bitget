package uta

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/UnipayFI/go-bitget/request"
	"github.com/shopspring/decimal"
)

// FixedLoanTerm is a fixed-rate loan duration in days. Additional terms may be
// supported by the exchange in the future.
type FixedLoanTerm string

const (
	FixedLoanTerm7D   FixedLoanTerm = "7"
	FixedLoanTerm14D  FixedLoanTerm = "14"
	FixedLoanTerm30D  FixedLoanTerm = "30"
	FixedLoanTerm60D  FixedLoanTerm = "60"
	FixedLoanTerm90D  FixedLoanTerm = "90"
	FixedLoanTerm180D FixedLoanTerm = "180"
)

// FixedLoanStatus is the lifecycle state of a UTA fixed-rate loan order.
type FixedLoanStatus string

const (
	FixedLoanStatusActive              FixedLoanStatus = "active"
	FixedLoanStatusPartiallyRepaid     FixedLoanStatus = "partiallyRepaid"
	FixedLoanStatusRepaid              FixedLoanStatus = "repaid"
	FixedLoanStatusConvertedToFloating FixedLoanStatus = "convertedToFloating"
)

// FixedLoanBorrowService -- POST /api/v3/account/fixed-loan/borrow (UTA trade)
//
// Creates a fixed-rate borrowing order for a coin, amount, and term. The
// current fixed rate is locked when the order is placed, funds are credited
// immediately, and interest is deducted at each full hour until maturity or
// early full repayment. Available only in UTA (not Basic or Isolated mode)
// when the repayment mode is "manual".
type FixedLoanBorrowService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewFixedLoanBorrowService(coin string, amount decimal.Decimal, term FixedLoanTerm) *FixedLoanBorrowService {
	return &FixedLoanBorrowService{c: c, body: map[string]any{
		"coin":   coin,
		"amount": amount.String(),
		"term":   string(term),
	}}
}

// SetAutoToFloating configures whether outstanding principal converts to
// floating-rate borrowing at maturity ("yes") or repays automatically ("no",
// default).
func (s *FixedLoanBorrowService) SetAutoToFloating(autoToFloating string) *FixedLoanBorrowService {
	s.body["autoToFloating"] = autoToFloating
	return s
}

func (s *FixedLoanBorrowService) Do(ctx context.Context) (*FixedLoanBorrowResult, error) {
	req := request.Post(ctx, s.c, "/api/v3/account/fixed-loan/borrow", s.body).WithSign()
	return request.Do[FixedLoanBorrowResult](req)
}

type FixedLoanBorrowResult struct {
	OrderID         string          `json:"orderId"`
	Coin            string          `json:"coin"`
	Amount          decimal.Decimal `json:"amount"`
	Term            FixedLoanTerm   `json:"term"`
	FixedHourlyRate decimal.Decimal `json:"fixedHourlyRate"`
	BorrowTime      time.Time       `json:"borrowTime,format:unixmilli"`
	MaturityTime    time.Time       `json:"maturityTime,format:unixmilli"`
	AutoToFloating  string          `json:"autoToFloating"` // yes, no
	Status          FixedLoanStatus `json:"status"`         // active, partiallyRepaid, repaid, convertedToFloating
}

// GetFixedLoanOrdersService -- GET /api/v3/account/fixed-loan/orders (UTA mgt. read)
//
// Returns in-progress fixed-rate borrowing orders (active or partiallyRepaid),
// sorted by creation time descending. For settled orders, use
// GetFixedLoanHistoryOrdersService.
type GetFixedLoanOrdersService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetFixedLoanOrdersService() *GetFixedLoanOrdersService {
	return &GetFixedLoanOrdersService{c: c, params: map[string]string{}}
}

// SetOrderID filters to a single order ID; when provided, other filters are
// ignored.
func (s *GetFixedLoanOrdersService) SetOrderID(orderID string) *GetFixedLoanOrdersService {
	s.params["orderId"] = orderID
	return s
}

func (s *GetFixedLoanOrdersService) SetCoin(coin string) *GetFixedLoanOrdersService {
	s.params["coin"] = coin
	return s
}

// SetStatus filters by order status (FixedLoanStatusActive or
// FixedLoanStatusPartiallyRepaid). All in-progress statuses are returned when
// omitted.
func (s *GetFixedLoanOrdersService) SetStatus(status FixedLoanStatus) *GetFixedLoanOrdersService {
	s.params["status"] = string(status)
	return s
}

func (s *GetFixedLoanOrdersService) Do(ctx context.Context) (*FixedLoanOrderList, error) {
	req := request.Get(ctx, s.c, "/api/v3/account/fixed-loan/orders", s.params).WithSign()
	return request.Do[FixedLoanOrderList](req)
}

// GetFixedLoanHistoryOrdersService -- GET /api/v3/account/fixed-loan/history-orders (UTA mgt. read)
//
// Returns settled fixed-rate borrowing orders (repaid or convertedToFloating)
// created within the last 90 days, sorted by creation time descending.
type GetFixedLoanHistoryOrdersService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetFixedLoanHistoryOrdersService() *GetFixedLoanHistoryOrdersService {
	return &GetFixedLoanHistoryOrdersService{c: c, params: map[string]string{}}
}

// SetOrderID filters to a single order ID; when provided, other filters are
// ignored.
func (s *GetFixedLoanHistoryOrdersService) SetOrderID(orderID string) *GetFixedLoanHistoryOrdersService {
	s.params["orderId"] = orderID
	return s
}

func (s *GetFixedLoanHistoryOrdersService) SetCoin(coin string) *GetFixedLoanHistoryOrdersService {
	s.params["coin"] = coin
	return s
}

// SetStatus filters by one or more settled statuses (FixedLoanStatusRepaid,
// FixedLoanStatusConvertedToFloating). Multiple values are comma-separated.
func (s *GetFixedLoanHistoryOrdersService) SetStatus(statuses ...FixedLoanStatus) *GetFixedLoanHistoryOrdersService {
	if len(statuses) == 0 {
		delete(s.params, "status")
		return s
	}
	parts := make([]string, len(statuses))
	for i, st := range statuses {
		parts[i] = string(st)
	}
	s.params["status"] = strings.Join(parts, ",")
	return s
}

// SetStartTime filters orders created at or after t (within the last 90 days).
func (s *GetFixedLoanHistoryOrdersService) SetStartTime(t time.Time) *GetFixedLoanHistoryOrdersService {
	s.params["startTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetEndTime filters orders created at or before t (max 90-day range).
func (s *GetFixedLoanHistoryOrdersService) SetEndTime(t time.Time) *GetFixedLoanHistoryOrdersService {
	s.params["endTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit sets the page size (default 10, max 100).
func (s *GetFixedLoanHistoryOrdersService) SetLimit(limit int) *GetFixedLoanHistoryOrdersService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *GetFixedLoanHistoryOrdersService) SetCursor(cursor string) *GetFixedLoanHistoryOrdersService {
	s.params["cursor"] = cursor
	return s
}

func (s *GetFixedLoanHistoryOrdersService) Do(ctx context.Context) (*FixedLoanOrderList, error) {
	req := request.Get(ctx, s.c, "/api/v3/account/fixed-loan/history-orders", s.params).WithSign()
	return request.Do[FixedLoanOrderList](req)
}

type FixedLoanOrderList struct {
	Cursor string           `json:"cursor"`
	List   []FixedLoanOrder `json:"list"`
}

type FixedLoanOrder struct {
	OrderID           string          `json:"orderId"`
	Coin              string          `json:"coin"`
	Amount            decimal.Decimal `json:"amount"`            // original principal borrowed (unchanged by renewal)
	OutstandingAmount decimal.Decimal `json:"outstandingAmount"` // original + cumulative renewed - cumulative repaid
	Term              FixedLoanTerm   `json:"term"`
	FixedRate         decimal.Decimal `json:"fixedRate"` // locked fixed annual rate
	PaidInterest      decimal.Decimal `json:"paidInterest"`
	PenaltyInterest   decimal.Decimal `json:"penaltyInterest"` // 0 when no early repayment has occurred
	BorrowTime        time.Time       `json:"borrowTime,format:unixmilli"`
	MaturityTime      time.Time       `json:"maturityTime,format:unixmilli"`
	AutoToFloating    string          `json:"autoToFloating"` // yes, no
	Status            FixedLoanStatus `json:"status"`         // active, partiallyRepaid, repaid, convertedToFloating
	UpdatedTime       time.Time       `json:"updatedTime,format:unixmilli"`
}

// FixedLoanRepayService -- POST /api/v3/account/fixed-loan/repay (UTA trade)
//
// Repays a fixed-rate order (in full or partially) before maturity. Early
// repayment charges penalty interest equal to repaid principal * remaining
// hours (rounded up) * hourly rate * 50%, deducted alongside principal from the
// account balance.
type FixedLoanRepayService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewFixedLoanRepayService(orderID, coin string, amount decimal.Decimal) *FixedLoanRepayService {
	return &FixedLoanRepayService{c: c, body: map[string]any{
		"orderId": orderID,
		"coin":    coin,
		"amount":  amount.String(),
	}}
}

func (s *FixedLoanRepayService) Do(ctx context.Context) (*FixedLoanRepayResult, error) {
	req := request.Post(ctx, s.c, "/api/v3/account/fixed-loan/repay", s.body).WithSign()
	return request.Do[FixedLoanRepayResult](req)
}

type FixedLoanRepayResult struct {
	OrderID           string          `json:"orderId"`
	RepaidAmount      decimal.Decimal `json:"repaidAmount"`
	PenaltyInterest   decimal.Decimal `json:"penaltyInterest"`
	RemainingHours    string          `json:"remainingHours"` // remaining hours to maturity (rounded up)
	OutstandingAmount decimal.Decimal `json:"outstandingAmount"`
	Status            FixedLoanStatus `json:"status"` // active, partiallyRepaid, repaid
	RepayTime         time.Time       `json:"repayTime,format:unixmilli"`
}

// FixedLoanRenewService -- POST /api/v3/account/fixed-loan/renew (UTA trade)
//
// Adds borrowing to an existing active/partiallyRepaid fixed-rate order (must
// have more than 6 hours remaining before maturity). Keeps the original order
// ID, locked rate, and maturity time.
type FixedLoanRenewService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewFixedLoanRenewService(orderID, coin string, amount decimal.Decimal) *FixedLoanRenewService {
	return &FixedLoanRenewService{c: c, body: map[string]any{
		"orderId": orderID,
		"coin":    coin,
		"amount":  amount.String(),
	}}
}

func (s *FixedLoanRenewService) Do(ctx context.Context) (*FixedLoanRenewResult, error) {
	req := request.Post(ctx, s.c, "/api/v3/account/fixed-loan/renew", s.body).WithSign()
	return request.Do[FixedLoanRenewResult](req)
}

type FixedLoanRenewResult struct {
	OrderID           string          `json:"orderId"`
	RenewedAmount     decimal.Decimal `json:"renewedAmount"`
	OutstandingAmount decimal.Decimal `json:"outstandingAmount"`
	FixedRate         decimal.Decimal `json:"fixedRate"` // locked fixed annual rate (kept from original order)
	MaturityTime      time.Time       `json:"maturityTime,format:unixmilli"`
	Status            FixedLoanStatus `json:"status"` // active
	RenewTime         time.Time       `json:"renewTime,format:unixmilli"`
}

// GetFixedLoanMaxRenewableService -- GET /api/v3/account/fixed-loan/max-renewable (UTA mgt. read)
//
// Returns the maximum renewable amount for a fixed-rate order, or 0 if the
// order cannot be renewed (settled, or less than 6 hours to maturity).
type GetFixedLoanMaxRenewableService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetFixedLoanMaxRenewableService(orderID, coin string) *GetFixedLoanMaxRenewableService {
	return &GetFixedLoanMaxRenewableService{c: c, params: map[string]string{
		"orderId": orderID,
		"coin":    coin,
	}}
}

func (s *GetFixedLoanMaxRenewableService) Do(ctx context.Context) (*FixedLoanMaxRenewable, error) {
	req := request.Get(ctx, s.c, "/api/v3/account/fixed-loan/max-renewable", s.params).WithSign()
	return request.Do[FixedLoanMaxRenewable](req)
}

type FixedLoanMaxRenewable struct {
	OrderID      string          `json:"orderId"`
	Coin         string          `json:"coin"`
	MaxRenewable decimal.Decimal `json:"maxRenewable"`
}

// GetFixedLoanRatesService -- GET /api/v3/account/fixed-loan/rates (UTA mgt. read)
//
// Returns the current reference fixed annual rates for a coin across configured
// terms (optionally filtered to a single term). The actually locked rate is
// returned when the borrow order is placed.
type GetFixedLoanRatesService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetFixedLoanRatesService(coin string) *GetFixedLoanRatesService {
	return &GetFixedLoanRatesService{c: c, params: map[string]string{
		"coin": coin,
	}}
}

// SetTerm filters rates to a single term (days). All configured terms are
// returned when omitted.
func (s *GetFixedLoanRatesService) SetTerm(term FixedLoanTerm) *GetFixedLoanRatesService {
	s.params["term"] = string(term)
	return s
}

func (s *GetFixedLoanRatesService) Do(ctx context.Context) (*FixedLoanRateList, error) {
	req := request.Get(ctx, s.c, "/api/v3/account/fixed-loan/rates", s.params).WithSign()
	return request.Do[FixedLoanRateList](req)
}

type FixedLoanRateList struct {
	List []FixedLoanRate `json:"list"`
}

type FixedLoanRate struct {
	Coin      string          `json:"coin"`
	Term      FixedLoanTerm   `json:"term"`
	FixedRate decimal.Decimal `json:"fixedRate"` // current fixed annual rate (6 decimal places)
	Ts        time.Time       `json:"ts,format:unixmilli"`
}
