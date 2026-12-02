package uta

import (
	"testing"

	"github.com/UnipayFI/go-bitget/common"
)

func TestCustodyDecode(t *testing.T) {
	// Verify all response shapes (including empty/null unbound sentinels) round-trip
	// and cover every documented JSON key.
	cases := []struct {
		label string
		raw   string
		dst   func() any
	}{
		{
			label: "custody/binding-info",
			raw:   `{"configType":"sub","channelList":[{"custodyChannel":"copper","bindStatus":"bound","subAccountList":[{"subUid":"19845521","accountType":"virtual","isCustodyManaged":"yes"},{"subUid":"19845530","accountType":"virtual","isCustodyManaged":"no"}],"bindTime":"1736908200000"},{"custodyChannel":"oasis","bindStatus":"unbound","subAccountList":[],"bindTime":""}]}`,
			dst:   func() any { return new(CustodyBindingInfo) },
		},
		{
			label: "custody/delegated-records",
			raw:   `{"list":[{"custodyChannel":"copper","uid":"19845521","type":"in","coin":"USDT","amount":"200000","ts":"1761959553000"}],"hasNext":false,"cursor":"1029384"}`,
			dst:   func() any { return new(CustodyDelegatedRecordList) },
		},
		{
			label: "custody/settlement-records",
			raw:   `{"list":[{"settlementId":"STL20261027001","custodyChannel":"copper","assetList":[{"coin":"USDT","amount":"500","direction":"custody_to_exchange","exchangeBalance":"99500","custodyBalance":"100000"},{"coin":"BTC","amount":"0.005","direction":"exchange_to_custody","exchangeBalance":"0.02","custodyBalance":"0.02"}],"periodStartTime":"1761444000000","periodEndTime":"1761530400000","ts":"1761530483000"}],"hasNext":false,"cursor":"88213"}`,
			dst:   func() any { return new(CustodySettlementRecordList) },
		},
		{
			label: "custody/assets",
			raw:   `{"list":[{"custodyChannel":"copper","mappedTotalUsdt":"101500","collateralTotalUsdt":"101500","assetList":[{"coin":"USDT","mappedAmount":"100000","collateralAmount":"100000","usdtValue":"100000"},{"coin":"BTC","mappedAmount":"0.02","collateralAmount":"0.02","usdtValue":"1500"}],"updateTime":"1761976800000"},{"custodyChannel":"oasis","mappedTotalUsdt":null,"collateralTotalUsdt":null,"assetList":[],"updateTime":null}]}`,
			dst:   func() any { return new(CustodyAssetList) },
		},
		{
			label: "user/create-custody-sub",
			raw:   `{"subUid":"19845530","username":"abc****@virtual-bitget.com","custodyChannel":"copper","status":"normal","note":"trading-01","createdTime":"1761980000123"}`,
			dst:   func() any { return new(CustodySubAccount) },
		},
		{
			label: "user/create-custody-sub-api",
			raw:   `{"subUid":"19845530","custodyChannel":"copper","apiKey":"key","secretKey":"sec","passphrase":"pass","permissions":["uta_trade"],"permissionType":"read_write","createdTime":"1761980000123"}`,
			dst:   func() any { return new(CustodySubAccountAPIKey) },
		},
		{
			label: "user/sub-list",
			raw:   `{"list":[{"subUid":"19845530","username":"abc****@virtual-bitget.com","status":"normal","accountMode":"UNIFIED","type":"virtual","note":"trading-01","custodyChannel":"copper","isCustodyManaged":false,"createdTime":"1740129303268","updatedTime":"1740129303268"}],"hasNext":false,"cursor":""}`,
			dst:   func() any { return new(SubAccountList) },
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

func TestCustody(t *testing.T) {
	c := testClient(t)
	if err := c.SyncServerTime(ctx(t)); err != nil {
		t.Fatalf("sync time: %v", err)
	}
	cx := ctx(t)

	channel := CustodyChannelCopper
	params := map[string]string{"custodyChannel": string(channel)}

	// Binding info (gates the rest: a non-custody key is a skip).
	binding, err := c.NewGetCustodyBindingInfoService(channel).Do(cx)
	if err != nil {
		if tolerable(t, "custody/binding-info", err) {
			t.Skip("account is not a custody user or channel not enabled")
		}
		t.Fatalf("custody binding-info: %v", err)
	}
	t.Logf("custody binding-info: configType=%s channels=%d", binding.ConfigType, len(binding.ChannelList))
	raw := fetchRawGet(t, c, cx, "/api/v3/custody/binding-info", params, true)
	assertCovers(t, "custody/binding-info", raw, binding)

	// Delegated deposit/withdrawal records.
	delegated, err := c.NewGetCustodyDelegatedRecordsService(channel).Do(cx)
	if err != nil {
		t.Fatalf("custody delegated-records: %v", err)
	}
	t.Logf("custody delegated-records: %d hasNext=%v cursor=%s", len(delegated.List), delegated.HasNext, delegated.Cursor)
	raw = fetchRawGet(t, c, cx, "/api/v3/custody/delegated-records", params, true)
	assertCovers(t, "custody/delegated-records", raw, delegated)

	// Settlement records.
	settlements, err := c.NewGetCustodySettlementRecordsService(channel).Do(cx)
	if err != nil {
		t.Fatalf("custody settlement-records: %v", err)
	}
	t.Logf("custody settlement-records: %d hasNext=%v cursor=%s", len(settlements.List), settlements.HasNext, settlements.Cursor)
	raw = fetchRawGet(t, c, cx, "/api/v3/custody/settlement-records", params, true)
	assertCovers(t, "custody/settlement-records", raw, settlements)

	// Mapped and collateral assets.
	assets, err := c.NewGetCustodyAssetsService(channel).Do(cx)
	if err != nil {
		t.Fatalf("custody assets: %v", err)
	}
	t.Logf("custody assets: %d channel(s)", len(assets.List))
	raw = fetchRawGet(t, c, cx, "/api/v3/custody/assets", params, true)
	assertCovers(t, "custody/assets", raw, assets)
}
