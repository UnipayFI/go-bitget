package uta

import (
	"testing"

	"github.com/UnipayFI/go-bitget/common"
)

func TestInsLoanDecode(t *testing.T) {
	cases := []struct {
		label string
		raw   string
		dst   func() any
	}{
		{
			label: "ins-loan/risk-unit",
			raw:   `{"riskUnitId":["1222222222","1222222223"],"riskUnitList":[{"unitId":"1222222222","clientType":"HFT","loanTradingAccountUids":["3333333331","3333333332"],"fundCustodySubAccountUids":["4444444441"]},{"unitId":"1222222223","clientType":"Hedge","loanTradingAccountUids":["3333333333"],"fundCustodySubAccountUids":["4444444442","4444444443"]}]}`,
			dst:   func() any { return new(InsLoanRiskUnit) },
		},
		{
			label: "ins-loan/max-transferable",
			raw:   `{"coin":"USDT","maxTransfer":"15000000","borrowMaxTransfer":"0"}`,
			dst:   func() any { return new(InsLoanMaxTransferable) },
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

func TestInsLoan(t *testing.T) {
	c := testClient(t)
	if err := c.SyncServerTime(ctx(t)); err != nil {
		t.Fatalf("sync time: %v", err)
	}
	cx := ctx(t)

	// Risk units (no params; parent account only).
	ru, err := c.NewGetInsLoanRiskUnitService().Do(cx)
	if err != nil {
		t.Fatalf("risk unit: %v", err)
	}
	t.Logf("risk units: %d", len(ru.RiskUnitID))
	raw := fetchRawGet(t, c, cx, "/api/v3/ins-loan/risk-unit", nil, true)
	assertCovers(t, "ins-loan/risk-unit", raw, ru)

	// Max transferable quantity (requires a UTA account in a risk unit).
	if len(ru.RiskUnitList) > 0 && len(ru.RiskUnitList[0].LoanTradingAccountUIDs) > 0 {
		u := ru.RiskUnitList[0]
		fromUID := u.LoanTradingAccountUIDs[0]
		toUID := u.UnitID
		if len(u.FundCustodySubAccountUIDs) > 0 {
			toUID = u.FundCustodySubAccountUIDs[0]
		}
		params := map[string]string{
			"toUserId":      toUID,
			"inAccountType": "uta",
			"coin":          "USDT",
			"fromUserId":    fromUID,
		}
		if mt, err := c.NewGetInsLoanMaxTransferableService(toUID, "uta", "USDT").SetFromUserID(fromUID).Do(cx); err != nil {
			if !tolerable(t, "ins-loan/max-transferable", err) {
				t.Fatalf("max transferable: %v", err)
			}
		} else {
			t.Logf("max transferable: coin=%s max=%s borrowMax=%s", mt.Coin, mt.MaxTransfer, mt.BorrowMaxTransfer)
			raw = fetchRawGet(t, c, cx, "/api/v3/ins-loan/max-transferable", params, true)
			assertCovers(t, "ins-loan/max-transferable", raw, mt)
		}
	}

	// Repayment orders (no required params).
	if repaid, err := c.NewGetInsLoanRepaidHistoryService().Do(cx); err != nil {
		if !tolerable(t, "ins-loan/repaid-history", err) {
			t.Fatalf("repaid history: %v", err)
		}
	} else {
		t.Logf("repaid orders: %d", len(repaid))
		raw = fetchRawGet(t, c, cx, "/api/v3/ins-loan/repaid-history", nil, true)
		assertCovers(t, "ins-loan/repaid-history", raw, repaid)
	}

	// Loan orders (no required params).
	if orders, err := c.NewGetInsLoanOrderService().Do(cx); err != nil {
		if !tolerable(t, "ins-loan/loan-order", err) {
			t.Fatalf("loan order: %v", err)
		}
	} else {
		t.Logf("loan orders: %d", len(orders))
		raw = fetchRawGet(t, c, cx, "/api/v3/ins-loan/loan-order", nil, true)
		assertCovers(t, "ins-loan/loan-order", raw, orders)
	}
}
