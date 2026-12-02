package uta

import (
	"context"
	"strconv"
	"time"

	"github.com/UnipayFI/go-bitget/request"
	"github.com/shopspring/decimal"
)

// GetCustodyBindingInfoService -- GET /api/v3/custody/binding-info (UTA mgt. read)
//
// Returns the binding details of custody channels. Under main-account
// configuration this returns the binding status and binding time of the bound
// channel; under sub-account configuration it also includes the member list of
// the custody sub-account group. Callable by the main account (all configured
// channels) or a custody management sub-account (its own channel only).
type GetCustodyBindingInfoService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetCustodyBindingInfoService(custodyChannel CustodyChannel) *GetCustodyBindingInfoService {
	return &GetCustodyBindingInfoService{c: c, params: map[string]string{
		"custodyChannel": string(custodyChannel),
	}}
}

func (s *GetCustodyBindingInfoService) Do(ctx context.Context) (*CustodyBindingInfo, error) {
	req := request.Get(ctx, s.c, "/api/v3/custody/binding-info", s.params).WithSign()
	return request.Do[CustodyBindingInfo](req)
}

type CustodyBindingInfo struct {
	ConfigType  string                  `json:"configType"` // master, sub
	ChannelList []CustodyChannelBinding `json:"channelList"`
}

type CustodyChannelBinding struct {
	CustodyChannel CustodyChannel         `json:"custodyChannel"` // copper, oasis, sinohope, fireblocks, osl
	BindStatus     string                 `json:"bindStatus"`     // unbound, bound
	SubAccountList []CustodySubAccountRef `json:"subAccountList"` // returned only for sub-account configuration
	BindTime       time.Time              `json:"bindTime,format:unixmilli"`
}

type CustodySubAccountRef struct {
	SubUID           string `json:"subUid"`
	AccountType      string `json:"accountType"`      // normal, virtual, custodian
	IsCustodyManaged string `json:"isCustodyManaged"` // yes, no
}

// GetCustodyDelegatedRecordsService -- GET /api/v3/custody/delegated-records (UTA mgt. read)
//
// Returns successfully processed delegated deposit ("in") and withdrawal ("out")
// records initiated by the custody platform, in descending order of completion
// time. startTime and endTime must be set together or both omitted (defaults to
// the last 30 days; up to 90 days per query within the last 6 months).
type GetCustodyDelegatedRecordsService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetCustodyDelegatedRecordsService(custodyChannel CustodyChannel) *GetCustodyDelegatedRecordsService {
	return &GetCustodyDelegatedRecordsService{c: c, params: map[string]string{
		"custodyChannel": string(custodyChannel),
	}}
}

// SetType filters by record type ("in" for delegated deposit, "out" for
// delegated withdrawal). All types are returned when omitted.
func (s *GetCustodyDelegatedRecordsService) SetType(recordType string) *GetCustodyDelegatedRecordsService {
	s.params["type"] = recordType
	return s
}

func (s *GetCustodyDelegatedRecordsService) SetCoin(coin string) *GetCustodyDelegatedRecordsService {
	s.params["coin"] = coin
	return s
}

// SetStartTime sets the query window start (must be paired with SetEndTime;
// span at most 90 days within the last 6 months).
func (s *GetCustodyDelegatedRecordsService) SetStartTime(t time.Time) *GetCustodyDelegatedRecordsService {
	s.params["startTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetEndTime sets the query window end (see SetStartTime).
func (s *GetCustodyDelegatedRecordsService) SetEndTime(t time.Time) *GetCustodyDelegatedRecordsService {
	s.params["endTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit sets the page size (default 100, max 100).
func (s *GetCustodyDelegatedRecordsService) SetLimit(limit string) *GetCustodyDelegatedRecordsService {
	s.params["limit"] = limit
	return s
}

func (s *GetCustodyDelegatedRecordsService) SetCursor(cursor string) *GetCustodyDelegatedRecordsService {
	s.params["cursor"] = cursor
	return s
}

func (s *GetCustodyDelegatedRecordsService) Do(ctx context.Context) (*CustodyDelegatedRecordList, error) {
	req := request.Get(ctx, s.c, "/api/v3/custody/delegated-records", s.params).WithSign()
	return request.Do[CustodyDelegatedRecordList](req)
}

type CustodyDelegatedRecordList struct {
	List    []CustodyDelegatedRecord `json:"list"`
	HasNext bool                     `json:"hasNext"`
	Cursor  string                   `json:"cursor"`
}

type CustodyDelegatedRecord struct {
	CustodyChannel CustodyChannel  `json:"custodyChannel"` // copper, oasis, sinohope, fireblocks, osl
	UID            string          `json:"uid"`
	Type           string          `json:"type"` // in, out
	Coin           string          `json:"coin"`
	Amount         decimal.Decimal `json:"amount"`
	Ts             time.Time       `json:"ts,format:unixmilli"`
}

// GetCustodySettlementRecordsService -- GET /api/v3/custody/settlement-records (UTA mgt. read)
//
// Returns successfully settled custody records together with their per-coin
// details, in descending order of settlement time. startTime and endTime filter
// by settlement time and must be set together or both omitted (defaults to the
// last 30 days; up to 90 days per query within the last 6 months).
type GetCustodySettlementRecordsService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetCustodySettlementRecordsService(custodyChannel CustodyChannel) *GetCustodySettlementRecordsService {
	return &GetCustodySettlementRecordsService{c: c, params: map[string]string{
		"custodyChannel": string(custodyChannel),
	}}
}

// SetStartTime sets the settlement time window start (must be paired with
// SetEndTime; span at most 90 days within the last 6 months).
func (s *GetCustodySettlementRecordsService) SetStartTime(t time.Time) *GetCustodySettlementRecordsService {
	s.params["startTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetEndTime sets the settlement time window end (see SetStartTime).
func (s *GetCustodySettlementRecordsService) SetEndTime(t time.Time) *GetCustodySettlementRecordsService {
	s.params["endTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit sets the page size (default 20, max 20).
func (s *GetCustodySettlementRecordsService) SetLimit(limit string) *GetCustodySettlementRecordsService {
	s.params["limit"] = limit
	return s
}

func (s *GetCustodySettlementRecordsService) SetCursor(cursor string) *GetCustodySettlementRecordsService {
	s.params["cursor"] = cursor
	return s
}

func (s *GetCustodySettlementRecordsService) Do(ctx context.Context) (*CustodySettlementRecordList, error) {
	req := request.Get(ctx, s.c, "/api/v3/custody/settlement-records", s.params).WithSign()
	return request.Do[CustodySettlementRecordList](req)
}

type CustodySettlementRecordList struct {
	List    []CustodySettlementRecord `json:"list"`
	HasNext bool                      `json:"hasNext"`
	Cursor  string                    `json:"cursor"`
}

type CustodySettlementRecord struct {
	SettlementID    string                   `json:"settlementId"`
	CustodyChannel  CustodyChannel           `json:"custodyChannel"` // copper, oasis, sinohope, fireblocks, osl
	AssetList       []CustodySettlementAsset `json:"assetList"`
	PeriodStartTime time.Time                `json:"periodStartTime,format:unixmilli"`
	PeriodEndTime   time.Time                `json:"periodEndTime,format:unixmilli"`
	Ts              time.Time                `json:"ts,format:unixmilli"`
}

type CustodySettlementAsset struct {
	Coin            string          `json:"coin"`
	Amount          decimal.Decimal `json:"amount"`
	Direction       string          `json:"direction"` // exchange_to_custody, custody_to_exchange
	ExchangeBalance decimal.Decimal `json:"exchangeBalance"`
	CustodyBalance  decimal.Decimal `json:"custodyBalance"`
}

// GetCustodyAssetsService -- GET /api/v3/custody/assets (UTA mgt. read)
//
// Returns the latest hourly snapshot of total mapped assets and collateral
// assets (in USDT) plus per-coin details for the requested custody channel.
// For unbound channels the total amounts and updateTime are null on the wire
// (decoded as zero) and assetList is empty.
type GetCustodyAssetsService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetCustodyAssetsService(custodyChannel CustodyChannel) *GetCustodyAssetsService {
	return &GetCustodyAssetsService{c: c, params: map[string]string{
		"custodyChannel": string(custodyChannel),
	}}
}

func (s *GetCustodyAssetsService) Do(ctx context.Context) (*CustodyAssetList, error) {
	req := request.Get(ctx, s.c, "/api/v3/custody/assets", s.params).WithSign()
	return request.Do[CustodyAssetList](req)
}

type CustodyAssetList struct {
	List []CustodyChannelAssets `json:"list"`
}

type CustodyChannelAssets struct {
	CustodyChannel      CustodyChannel  `json:"custodyChannel"`      // copper, oasis, sinohope, fireblocks, osl
	MappedTotalUSDT     decimal.Decimal `json:"mappedTotalUsdt"`     // zero when unbound (null on wire)
	CollateralTotalUSDT decimal.Decimal `json:"collateralTotalUsdt"` // zero when unbound (null on wire)
	AssetList           []CustodyAsset  `json:"assetList"`
	UpdateTime          time.Time       `json:"updateTime,format:unixmilli"` // zero when unbound (null on wire)
}

type CustodyAsset struct {
	Coin             string          `json:"coin"`
	MappedAmount     decimal.Decimal `json:"mappedAmount"`
	CollateralAmount decimal.Decimal `json:"collateralAmount"`
	USDTValue        decimal.Decimal `json:"usdtValue"`
}

// CreateCustodySubAccountService -- POST /api/v3/user/create-custody-sub (UTA mgt. read & write)
//
// Creates a virtual sub-account in the custody sub-account group of the
// specified channel (copper, oasis, sinohope, osl; Fireblocks only supports
// main-account configuration). The account mode is fixed to unified account;
// username must contain only lowercase letters (max 20 chars). Main account
// only.
type CreateCustodySubAccountService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewCreateCustodySubAccountService(custodyChannel CustodyChannel, username string) *CreateCustodySubAccountService {
	return &CreateCustodySubAccountService{c: c, body: map[string]any{
		"custodyChannel": string(custodyChannel),
		"username":       username,
	}}
}

// SetNote sets the sub-account note (max 50 chars).
func (s *CreateCustodySubAccountService) SetNote(note string) *CreateCustodySubAccountService {
	s.body["note"] = note
	return s
}

func (s *CreateCustodySubAccountService) Do(ctx context.Context) (*CustodySubAccount, error) {
	req := request.Post(ctx, s.c, "/api/v3/user/create-custody-sub", s.body).WithSign()
	return request.Do[CustodySubAccount](req)
}

type CustodySubAccount struct {
	SubUID         string         `json:"subUid"`
	Username       string         `json:"username"`
	CustodyChannel CustodyChannel `json:"custodyChannel"` // copper, oasis, sinohope, osl
	Status         string         `json:"status"`         // normal
	Note           string         `json:"note"`
	CreatedTime    time.Time      `json:"createdTime,format:unixmilli"`
}

// CreateCustodySubAccountAPIKeyService -- POST /api/v3/user/create-custody-sub-api (UTA mgt. read & write)
//
// Creates an API key for a virtual sub-account in a custody sub-account group
// (creating keys for the custody management sub-account is not supported).
// permissionType is "read_only" or "read_write"; permissions are "uta_mgt" /
// "uta_trade". SecretKey is returned only once upon creation. Main account
// only.
type CreateCustodySubAccountAPIKeyService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewCreateCustodySubAccountAPIKeyService(subUID, permissionType, passphrase string, permissions []string) *CreateCustodySubAccountAPIKeyService {
	return &CreateCustodySubAccountAPIKeyService{c: c, body: map[string]any{
		"subUid":         subUID,
		"permissions":    permissions,
		"permissionType": permissionType,
		"passphrase":     passphrase,
	}}
}

// SetNote sets the API key note (max 50 chars).
func (s *CreateCustodySubAccountAPIKeyService) SetNote(note string) *CreateCustodySubAccountAPIKeyService {
	s.body["note"] = note
	return s
}

func (s *CreateCustodySubAccountAPIKeyService) Do(ctx context.Context) (*CustodySubAccountAPIKey, error) {
	req := request.Post(ctx, s.c, "/api/v3/user/create-custody-sub-api", s.body).WithSign()
	return request.Do[CustodySubAccountAPIKey](req)
}

type CustodySubAccountAPIKey struct {
	SubUID         string         `json:"subUid"`
	CustodyChannel CustodyChannel `json:"custodyChannel"` // copper, oasis, sinohope, osl
	APIKey         string         `json:"apiKey"`
	SecretKey      string         `json:"secretKey"` // returned only once upon creation
	Passphrase     string         `json:"passphrase"`
	Permissions    []string       `json:"permissions"`    // uta_mgt, uta_trade
	PermissionType string         `json:"permissionType"` // read_only, read_write
	CreatedTime    time.Time      `json:"createdTime,format:unixmilli"`
}
