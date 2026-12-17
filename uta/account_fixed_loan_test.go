package uta

import (
	"testing"

	"github.com/UnipayFI/go-bitget/common"
)

func TestFixedLoanDecode(t *testing.T) {
	// Verify all fixed-rate loan response shapes and the updated CoinAsset.loan
	// field decode cleanly and cover every documented JSON key.
	cases := []struct {
		label string
		raw   string
		dst   func() any
	}{
		{
			label: "account/fixed-loan/borrow",
			raw:   `{"orderId":"1234567890123456789","coin":"USDT","amount":"10000","term":"30","fixedHourlyRate":"0.087600","borrowTime":"1790000000000","maturityTime":"1792592000000","autoToFloating":"no","status":"active"}`,
			dst:   func() any { return new(FixedLoanBorrowResult) },
		},
		{
			label: "account/fixed-loan/orders",
			raw:   `{"cursor":"1234567890123456788","list":[{"orderId":"1234567890123456789","coin":"USDT","amount":"10000","outstandingAmount":"12000","term":"30","fixedRate":"0.087600","paidInterest":"2.75","penaltyInterest":"0","borrowTime":"1790000000000","maturityTime":"1792592000000","autoToFloating":"no","status":"active","updatedTime":"1790090000000"}]}`,
			dst:   func() any { return new(FixedLoanOrderList) },
		},
		{
			label: "account/fixed-loan/history-orders",
			raw:   `{"cursor":"1234567890123456790","list":[{"orderId":"1234567890123456780","coin":"USDT","amount":"10000","outstandingAmount":"0","term":"30","fixedRate":"0.087600","paidInterest":"72","penaltyInterest":"0","borrowTime":"1790000000000","maturityTime":"1792592000000","autoToFloating":"no","status":"repaid","updatedTime":"1792592000000"}]}`,
			dst:   func() any { return new(FixedLoanOrderList) },
		},
		{
			label: "account/fixed-loan/repay",
			raw:   `{"orderId":"1234567890123456789","repaidAmount":"1000","penaltyInterest":"0.5","remainingHours":"100","outstandingAmount":"11000","status":"partiallyRepaid","repayTime":"1790200000000"}`,
			dst:   func() any { return new(FixedLoanRepayResult) },
		},
		{
			label: "account/fixed-loan/renew",
			raw:   `{"orderId":"1234567890123456789","renewedAmount":"2000","outstandingAmount":"12000","fixedRate":"0.087600","maturityTime":"1792592000000","status":"active","renewTime":"1790090000000"}`,
			dst:   func() any { return new(FixedLoanRenewResult) },
		},
		{
			label: "account/fixed-loan/max-renewable",
			raw:   `{"orderId":"1234567890123456789","coin":"USDT","maxRenewable":"35000"}`,
			dst:   func() any { return new(FixedLoanMaxRenewable) },
		},
		{
			label: "account/fixed-loan/rates",
			raw:   `{"list":[{"coin":"USDT","term":"7","fixedRate":"0.065000","ts":"1789996400000"},{"coin":"USDT","term":"30","fixedRate":"0.087600","ts":"1789996400000"}]}`,
			dst:   func() any { return new(FixedLoanRateList) },
		},
		{
			label: "account/assets/coin",
			raw:   `{"coin":"USDT","equity":"6.19300826","usdValue":"6.19299777","balance":"6.19300826","balanceOriginal":"6.19300826","available":"6.19300826","debt":"0","loan":"0","locked":"0","interestBase":"0","collateralLimitStatus":"normal"}`,
			dst:   func() any { return new(CoinAsset) },
		},
	}

	for _, tc := range cases {
		dst := tc.dst()
		if err := common.JSONUnmarshal([]byte(tc.raw), dst); err != nil {
			t.Fatalf("%s: unmarshal: %v", tc.label, err)
		}
		assertCovers(t, tc.label, []byte(tc.raw), dst)
	}
}

func TestFixedLoan(t *testing.T) {
	c := testClient(t)
	if err := c.SyncServerTime(ctx(t)); err != nil {
		t.Fatalf("sync time: %v", err)
	}
	cx := ctx(t)

	// Fixed-rate loan rates.
	rates, err := c.NewGetFixedLoanRatesService("USDT").Do(cx)
	if err != nil {
		if !tolerable(t, "account/fixed-loan/rates", err) {
			t.Fatalf("fixed loan rates: %v", err)
		}
	} else {
		t.Logf("fixed loan rates: %d", len(rates.List))
		raw := fetchRawGet(t, c, cx, "/api/v3/account/fixed-loan/rates",
			map[string]string{"coin": "USDT"}, true)
		assertCovers(t, "account/fixed-loan/rates", raw, rates)
	}

	// Active fixed-rate loan orders.
	orders, err := c.NewGetFixedLoanOrdersService().Do(cx)
	if err != nil {
		if !tolerable(t, "account/fixed-loan/orders", err) {
			t.Fatalf("fixed loan orders: %v", err)
		}
	} else {
		t.Logf("fixed loan orders: %d cursor=%s", len(orders.List), orders.Cursor)
		raw := fetchRawGet(t, c, cx, "/api/v3/account/fixed-loan/orders", nil, true)
		assertCovers(t, "account/fixed-loan/orders", raw, orders)

		// Max renewable (requires an active order ID).
		if len(orders.List) > 0 {
			o := orders.List[0]
			maxRenew, err := c.NewGetFixedLoanMaxRenewableService(o.OrderID, o.Coin).Do(cx)
			if err != nil {
				if !tolerable(t, "account/fixed-loan/max-renewable", err) {
					t.Fatalf("fixed loan max renewable: %v", err)
				}
			} else {
				t.Logf("fixed loan max renewable: orderId=%s max=%s", maxRenew.OrderID, maxRenew.MaxRenewable)
				raw = fetchRawGet(t, c, cx, "/api/v3/account/fixed-loan/max-renewable",
					map[string]string{"orderId": o.OrderID, "coin": o.Coin}, true)
				assertCovers(t, "account/fixed-loan/max-renewable", raw, maxRenew)
			}
		}
	}

	// Settled fixed-rate loan history orders.
	history, err := c.NewGetFixedLoanHistoryOrdersService().Do(cx)
	if err != nil {
		if !tolerable(t, "account/fixed-loan/history-orders", err) {
			t.Fatalf("fixed loan history orders: %v", err)
		}
	} else {
		t.Logf("fixed loan history orders: %d cursor=%s", len(history.List), history.Cursor)
		raw := fetchRawGet(t, c, cx, "/api/v3/account/fixed-loan/history-orders", nil, true)
		assertCovers(t, "account/fixed-loan/history-orders", raw, history)
	}
}
