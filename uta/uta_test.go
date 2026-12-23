package uta

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/UnipayFI/go-bitget/client"
)

// testClient builds an authenticated UTA client from environment variables.
// Tests that need private endpoints skip themselves when credentials are
// absent so the suite stays runnable without secrets.
func testClient(t *testing.T) *UTAClient {
	t.Helper()
	apiKey := os.Getenv("BITGET_API_KEY")
	apiSecret := os.Getenv("BITGET_API_SECRET")
	passphrase := os.Getenv("BITGET_PASSPHRASE")
	if apiKey == "" || apiSecret == "" || passphrase == "" {
		t.Skip("BITGET_API_KEY/SECRET/PASSPHRASE not set; skipping private test")
	}
	opts := []client.Options{
		client.WithAuth(apiKey, apiSecret, passphrase),
	}
	if proxy := os.Getenv("BITGET_PROXY"); proxy != "" {
		opts = append(opts, client.WithProxy(proxy))
	}
	return NewUTAClient(opts...)
}

func testPublicClient() *UTAClient {
	opts := []client.Options{}
	if proxy := os.Getenv("BITGET_PROXY"); proxy != "" {
		opts = append(opts, client.WithProxy(proxy))
	}
	return NewUTAClient(opts...)
}

func ctx(t *testing.T) context.Context {
	t.Helper()
	c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return c
}

func TestServerTime(t *testing.T) {
	c := testPublicClient()
	resp, err := c.NewGetServerTimeService().Do(ctx(t))
	if err != nil {
		t.Fatalf("server time: %v", err)
	}
	t.Logf("serverTime=%s (%d) serverTimeMicros=%d", resp.ServerTime, resp.ServerTime.UnixMilli(), resp.ServerTimeMicros.UnixMicro())
	if resp.ServerTime.IsZero() {
		t.Fatal("server time is zero")
	}
	if resp.ServerTimeMicros.IsZero() {
		t.Fatal("server time micros is zero")
	}
	raw := fetchRawGet(t, c, ctx(t), "/api/v3/market/time", nil, false)
	assertCovers(t, "market/time", raw, resp)
}

func TestAccountAssets(t *testing.T) {
	c := testClient(t)
	if err := c.SyncServerTime(ctx(t)); err != nil {
		t.Fatalf("sync time: %v", err)
	}
	cx := ctx(t)
	resp, err := c.NewGetAccountAssetsService().Do(cx)
	if err != nil {
		t.Fatalf("account assets: %v", err)
	}
	t.Logf("accountEquity=%s usdtEquity=%s assets=%d",
		resp.AccountEquity, resp.USDTEquity, len(resp.Assets))
	for _, a := range resp.Assets {
		t.Logf("  %s balance=%s available=%s usdValue=%s", a.Coin, a.Balance, a.Available, a.USDValue)
	}
	raw := fetchRawGet(t, c, cx, "/api/v3/account/assets", nil, true)
	assertCovers(t, "account/assets", raw, resp)
}

func TestCoins(t *testing.T) {
	c := testPublicClient()
	cx := ctx(t)
	params := map[string]string{"coin": "BTC"}
	list, err := c.NewGetCoinsService().SetCoin("BTC").Do(cx)
	if err != nil {
		t.Fatalf("coins: %v", err)
	}
	if len(list) == 0 || len(list[0].Chains) == 0 {
		t.Fatal("no BTC coin/chains returned")
	}
	t.Logf("BTC: %+v", list[0])
	raw := fetchRawGet(t, c, cx, "/api/v3/market/coins", params, false)
	assertCovers(t, "market/coins", raw, list)
}

func TestAnnouncements(t *testing.T) {
	c := testPublicClient()
	cx := ctx(t)
	params := map[string]string{"language": string(AnnouncementLanguageEnUS)}
	page, err := c.NewGetAnnouncementsService(AnnouncementLanguageEnUS).Do(cx)
	if err != nil {
		t.Fatalf("announcements: %v", err)
	}
	if len(page.List) == 0 {
		t.Fatal("no announcements returned")
	}
	t.Logf("first: %+v cursor=%s", page.List[0], page.Cursor)
	if page.List[0].CreatedTime.IsZero() {
		t.Fatal("announcement createdTime is zero")
	}
	raw := fetchRawGet(t, c, cx, "/api/v3/public/annoucements", params, false)
	assertCovers(t, "public/annoucements", raw, page)

	filtered, err := c.NewGetAnnouncementsService(AnnouncementLanguageEnUS).
		SetAnnType(AnnouncementTypeTradingCompetitionsPromotions).
		SetLimit(2).
		Do(cx)
	if err != nil {
		t.Fatalf("announcements trading_competitions_promotions: %v", err)
	}
	if len(filtered.List) > 0 && filtered.List[0].AnnType != AnnouncementTypeTradingCompetitionsPromotions {
		t.Fatalf("filtered annType = %q, want %q", filtered.List[0].AnnType, AnnouncementTypeTradingCompetitionsPromotions)
	}
}

func TestInstruments(t *testing.T) {
	c := testPublicClient()
	cx := ctx(t)
	for _, cat := range []Category{CategorySpot, CategoryMargin, CategoryUSDTFutures, CategoryCoinFutures, CategoryUSDCFutures} {
		list, err := c.NewGetInstrumentsService(cat).Do(cx)
		if err != nil {
			t.Fatalf("instruments %s: %v", cat, err)
		}
		if len(list) == 0 {
			t.Fatalf("no %s instruments returned", cat)
		}
		t.Logf("%s first: %+v", cat, list[0])
		params := map[string]string{"category": string(cat)}
		raw := fetchRawGet(t, c, cx, "/api/v3/market/instruments", params, false)
		assertCovers(t, "market/instruments "+string(cat), raw, list)
	}
}
