package uta

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/UnipayFI/go-bitget/client"
	"github.com/UnipayFI/go-bitget/common"
)

func TestP2PChatDecode(t *testing.T) {
	// Verify all P2P chat, counterparty, and updated P2P order response shapes
	// decode cleanly and cover every documented JSON key.
	cases := []struct {
		label string
		raw   string
		dst   func() any
	}{
		{
			label: "p2p/pending-orders",
			raw:   `{"items":[{"orderId":"ORD123456","side":"sell","token":"USDT","fiat":"CNY","price":"7.28","amount":"728","quantity":"100","fee":"0","counterparty":"UserA","counterpartyRealName":"Lucia Fernandez","status":"pending_release","createdTime":"1740000000000","updatedTime":"1740000001000"}],"nextId":"ORD123455"}`,
			dst:   func() any { return new(P2POrders) },
		},
		{
			label: "p2p/chat-list",
			raw:   `{"items":[{"orderId":"1328765432109876543","side":"sell","orderStatus":"pending_release","counterparty":"Lu***92","unreadCount":1}],"cursor":""}`,
			dst:   func() any { return new(P2PChatList) },
		},
		{
			label: "p2p/chat-messages",
			raw:   `{"list":[{"msgId":"5021","orderId":"1328765432109876543","contentSource":1,"senderNickName":"Lu***92","selfFlag":"no","contentType":1,"content":"I have paid. Please check your account.","createdTime":"1797998036445"}],"cursor":""}`,
			dst:   func() any { return new(P2PChatMessages) },
		},
		{
			label: "p2p/upload-file",
			raw:   `{"filePath":"p2p/chat/123456789/1328765432109876543/3f2a9c.png","fileType":"image"}`,
			dst:   func() any { return new(P2PUploadedFile) },
		},
		{
			label: "p2p/download-file",
			raw:   `{"orderId":"1328765432109876543","fileType":"image","fileName":"transfer.jpg","fileSize":"184233","downloadUrl":"https://cdn.bitget.com/p2p/chat/transfer.jpg?sig=abc"}`,
			dst:   func() any { return new(P2PDownloadFile) },
		},
		{
			label: "p2p/chat-send",
			raw:   `{"msgId":"5022","orderId":"1328765432109876543","clientRequestId":"ord1328765msg01","createdTime":"1797998040711"}`,
			dst:   func() any { return new(P2PChatSendResult) },
		},
		{
			label: "p2p/chat-read",
			raw:   `{"readUpTo":"5021","unreadCount":"0"}`,
			dst:   func() any { return new(P2PChatReadResult) },
		},
		{
			label: "p2p/counterparty-info",
			raw:   `{"nickName":"Lu***92","realName":"Lucia Fernandez","role":"buyer","isMerchant":"yes","accountLevel":"advanced","kycLevel":"basic","emailBound":"yes","mobileBound":"yes","completedOrderNum":"500","completedOrderNum30D":"49","completedRate30D":"0.98","avgPayTime30D":"3","avgReleaseTime30D":"5","tradeVolume30D":"12000","positiveRate":"0.99","appealCount30D":"0","firstTrade":"no","registerTime":"1600000000000"}`,
			dst:   func() any { return new(P2PCounterpartyInfo) },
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestP2PUploadChatFileMultipart(t *testing.T) {
	c := NewUTAClient(
		client.WithBaseURL("https://example.invalid"),
		client.WithAuth("k", "s", "p"),
	)
	c.GetHttpClient().SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v3/p2p/upload-file" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		ct := r.Header.Get("Content-Type")
		if !strings.HasPrefix(ct, "multipart/form-data; boundary=") {
			t.Errorf("Content-Type = %q, want multipart/form-data", ct)
		}
		if r.Header.Get("ACCESS-SIGN") == "" {
			t.Error("missing ACCESS-SIGN header")
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parse multipart: %v", err)
		}
		if got := r.FormValue("orderId"); got != "1328765432109876543" {
			t.Errorf("orderId = %q, want 1328765432109876543", got)
		}
		f, hdr, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		defer f.Close()
		if hdr.Filename != "receipt.png" {
			t.Errorf("filename = %q, want receipt.png", hdr.Filename)
		}
		data, err := io.ReadAll(f)
		if err != nil || string(data) != "png-bytes" {
			t.Errorf("file content = %q (%v), want png-bytes", string(data), err)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"code":"00000","msg":"success","requestTime":1797998050000,"data":{"filePath":"p2p/chat/1/2/receipt.png","fileType":"image"}}`)),
		}, nil
	}))

	res, err := c.NewUploadP2PChatFileService("1328765432109876543", "receipt.png", strings.NewReader("png-bytes")).Do(context.Background())
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if res.FilePath != "p2p/chat/1/2/receipt.png" || res.FileType != P2PChatMessageTypeImage {
		t.Fatalf("unexpected upload response: %+v", res)
	}
}

func TestP2P(t *testing.T) {
	c := testClient(t)
	if err := c.SyncServerTime(ctx(t)); err != nil {
		t.Fatalf("sync time: %v", err)
	}
	cx := ctx(t)

	// Supported currencies.
	currencies, err := c.NewGetP2PCurrenciesService().Do(cx)
	if err != nil {
		if tolerable(t, "p2p/currencies", err) {
			t.Skip("account is not registered as a P2P user")
		}
		t.Fatalf("p2p currencies: %v", err)
	}
	t.Logf("p2p currencies: tokens=%d fiats=%d", len(currencies.TokenDetailList), len(currencies.FiatDetailList))
	raw := fetchRawGet(t, c, cx, "/api/v3/p2p/currencies", nil, true)
	assertCovers(t, "p2p/currencies", raw, currencies)

	// Caller's payment methods.
	payMethods, err := c.NewGetP2PPayMethodsService().Do(cx)
	if err != nil {
		t.Fatalf("p2p pay methods: %v", err)
	}
	t.Logf("p2p pay methods: %d", len(payMethods))
	raw = fetchRawGet(t, c, cx, "/api/v3/p2p/pay-method", nil, true)
	assertCovers(t, "p2p/pay-method", raw, payMethods)

	// Caller's merchant profile.
	userInfo, err := c.NewGetP2PUserInfoService().Do(cx)
	if err != nil {
		t.Fatalf("p2p user info: %v", err)
	}
	t.Logf("p2p user info: uid=%s level=%s", userInfo.UID, userInfo.AccountLevel)
	raw = fetchRawGet(t, c, cx, "/api/v3/p2p/user-info", nil, true)
	assertCovers(t, "p2p/user-info", raw, userInfo)

	// P2P balance for USDT.
	balance, err := c.NewGetP2PBalanceService("USDT").Do(cx)
	if err != nil {
		t.Fatalf("p2p balance: %v", err)
	}
	t.Logf("p2p balance: token=%s available=%s", balance.Token, balance.AvailableBalance)
	raw = fetchRawGet(t, c, cx, "/api/v3/p2p/balance", map[string]string{"token": "USDT"}, true)
	assertCovers(t, "p2p/balance", raw, balance)

	// Caller's own ads.
	myAds, err := c.NewGetP2PMyAdsService().Do(cx)
	if err != nil {
		t.Fatalf("p2p my ads: %v", err)
	}
	t.Logf("p2p my ads: %d nextId=%s", len(myAds.Items), myAds.NextID)
	raw = fetchRawGet(t, c, cx, "/api/v3/p2p/my-ads", nil, true)
	assertCovers(t, "p2p/my-ads", raw, myAds)

	// Pending orders.
	pending, err := c.NewGetP2PPendingOrdersService().Do(cx)
	if err != nil {
		t.Fatalf("p2p pending orders: %v", err)
	}
	t.Logf("p2p pending orders: %d nextId=%s", len(pending.Items), pending.NextID)
	raw = fetchRawGet(t, c, cx, "/api/v3/p2p/pending-orders", nil, true)
	assertCovers(t, "p2p/pending-orders", raw, pending)

	// All orders.
	allOrders, err := c.NewGetP2PAllOrdersService().Do(cx)
	if err != nil {
		t.Fatalf("p2p all orders: %v", err)
	}
	t.Logf("p2p all orders: %d nextId=%s", len(allOrders.Items), allOrders.NextID)
	raw = fetchRawGet(t, c, cx, "/api/v3/p2p/all-orders", nil, true)
	assertCovers(t, "p2p/all-orders", raw, allOrders)

	// Order chats (requires Advanced merchant or higher).
	chatList, err := c.NewGetP2PChatListService().Do(cx)
	if err != nil {
		if !tolerable(t, "p2p/chat-list", err) {
			t.Fatalf("p2p chat list: %v", err)
		}
	} else {
		t.Logf("p2p chat list: %d cursor=%s", len(chatList.Items), chatList.Cursor)
		raw = fetchRawGet(t, c, cx, "/api/v3/p2p/chat-list", nil, true)
		assertCovers(t, "p2p/chat-list", raw, chatList)

		if len(chatList.Items) > 0 {
			orderID := chatList.Items[0].OrderID
			msgs, err := c.NewGetP2PChatMessagesService(orderID).Do(cx)
			if err != nil {
				if !tolerable(t, "p2p/chat-messages", err) {
					t.Fatalf("p2p chat messages: %v", err)
				}
			} else {
				t.Logf("p2p chat messages: %d cursor=%s", len(msgs.List), msgs.Cursor)
				raw = fetchRawGet(t, c, cx, "/api/v3/p2p/chat-messages", map[string]string{"orderId": orderID}, true)
				assertCovers(t, "p2p/chat-messages", raw, msgs)
			}

			cp, err := c.NewGetP2PCounterpartyInfoService(orderID).Do(cx)
			if err != nil {
				if !tolerable(t, "p2p/counterparty-info", err) {
					t.Fatalf("p2p counterparty info: %v", err)
				}
			} else {
				t.Logf("p2p counterparty info: nick=%s role=%s", cp.NickName, cp.Role)
				raw = fetchRawGet(t, c, cx, "/api/v3/p2p/counterparty-info", map[string]string{"orderId": orderID}, true)
				assertCovers(t, "p2p/counterparty-info", raw, cp)
			}
		}
	}
}
