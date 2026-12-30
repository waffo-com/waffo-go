// README demo mirror tests that run fully offline.
//
// Unlike readme_demo_test.go (sandbox-backed and explicitly enabled with WAFFO_E2E=1),
// these tests stub the HTTP transport with a locally generated key pair, so
// they always run and prove the README demo call patterns compile and behave
// as documented: custom transport injection, order capture, and subscription
// update.
package test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	waffo "github.com/waffo-com/waffo-go/v2"
	"github.com/waffo-com/waffo-go/v2/config"
	"github.com/waffo-com/waffo-go/v2/core"
	waffoErrors "github.com/waffo-com/waffo-go/v2/errors"
	"github.com/waffo-com/waffo-go/v2/net"
	"github.com/waffo-com/waffo-go/v2/types/order"
	"github.com/waffo-com/waffo-go/v2/types/refund"
	"github.com/waffo-com/waffo-go/v2/types/subscription"
	"github.com/waffo-com/waffo-go/v2/types/wallet"
	"github.com/waffo-com/waffo-go/v2/utils"
)

func TestReadmeDemoOffline_ReadmesUseCurrentAPIsAndSafeRequestIDs(t *testing.T) {
	readmePaths := []string{"../README.md", "../README_CN.md"}
	// Standalone Go module checkouts do not include the monorepo source READMEs.
	if _, err := os.Stat("../../../README.md"); err == nil {
		readmePaths = append(readmePaths, "../../../README.md", "../../../README_CN.md")
	} else if !os.IsNotExist(err) {
		t.Fatalf("inspect monorepo README: %v", err)
	}

	for _, readmePath := range readmePaths {
		content, err := os.ReadFile(readmePath)
		if err != nil {
			t.Fatalf("read %s: %v", readmePath, err)
		}
		for _, stale := range []string{
			`fmt.Sprintf("%x", time.Now().UnixNano())[:32]`,
			"client.Order().Query(",
			"client.Order().Close(",
			"client.Refund().Query(",
			"order.QueryOrderParams",
			"order.CloseOrderParams",
			"refund.QueryRefundParams",
			"SubscriptionPlanID:",
			"BillingCycle:",
			"resp.ResultCode",
			"resp.ResultMsg",
		} {
			if strings.Contains(string(content), stale) {
				t.Errorf("%s contains stale or unsafe README code %q", readmePath, stale)
			}
		}
	}

	requestID := fmt.Sprintf("%032x", time.Now().UnixNano())
	if len(requestID) != 32 {
		t.Fatalf("README request ID format produced %d characters: %q", len(requestID), requestID)
	}
}

func TestReadmeDemoOffline_ErrorTypeTablesMatchSDKCodes(t *testing.T) {
	tests := []struct {
		path string
		rows []string
	}{
		{"../README.md", []string{
			fmt.Sprintf("| `WaffoError` | `%s` | Invalid public key |", waffoErrors.CodeInvalidPublicKey),
			fmt.Sprintf("| `WaffoError` | `%s` | Failed to sign request data |", waffoErrors.CodeSigningFailed),
			fmt.Sprintf("| `WaffoError` | `%s` | Response signature verification failed |", waffoErrors.CodeVerificationFailed),
			fmt.Sprintf("| `WaffoError` | `%s` | Request serialization failed |", waffoErrors.CodeSerializationFailed),
			fmt.Sprintf("| `WaffoError` | `%s` | Unexpected SDK error |", waffoErrors.CodeUnexpectedError),
			fmt.Sprintf("| `WaffoError` | `%s` | Invalid private key |", waffoErrors.CodeInvalidPrivateKey),
			fmt.Sprintf("| `WaffoUnknownStatusError` | `%s` | Network error, unknown status |", waffoErrors.CodeNetworkError),
			fmt.Sprintf("| `WaffoUnknownStatusError` | `%s` | Server returned unknown status |", waffoErrors.CodeUnknownStatus),
		}},
		{"../README_CN.md", []string{
			fmt.Sprintf("| `WaffoError` | `%s` | 无效的公钥 |", waffoErrors.CodeInvalidPublicKey),
			fmt.Sprintf("| `WaffoError` | `%s` | 请求数据签名失败 |", waffoErrors.CodeSigningFailed),
			fmt.Sprintf("| `WaffoError` | `%s` | 响应签名验证失败 |", waffoErrors.CodeVerificationFailed),
			fmt.Sprintf("| `WaffoError` | `%s` | 请求序列化失败 |", waffoErrors.CodeSerializationFailed),
			fmt.Sprintf("| `WaffoError` | `%s` | SDK 未知错误 |", waffoErrors.CodeUnexpectedError),
			fmt.Sprintf("| `WaffoError` | `%s` | 无效的私钥 |", waffoErrors.CodeInvalidPrivateKey),
			fmt.Sprintf("| `WaffoUnknownStatusError` | `%s` | 网络错误，状态未知 |", waffoErrors.CodeNetworkError),
			fmt.Sprintf("| `WaffoUnknownStatusError` | `%s` | 服务端返回未知状态 |", waffoErrors.CodeUnknownStatus),
		}},
	}

	for _, tt := range tests {
		content, err := os.ReadFile(tt.path)
		if err != nil {
			t.Fatalf("read %s: %v", tt.path, err)
		}
		for _, row := range tt.rows {
			if !strings.Contains(string(content), row) {
				t.Errorf("%s is missing SDK error row %q", tt.path, row)
			}
		}
	}
}

func TestReadmeDemoOffline_CreateExamplesIncludeRequiredUserEmail(t *testing.T) {
	tests := []struct {
		path         string
		startHeading string
		endHeading   string
	}{
		{"../README.md", "### 2. Create a Payment Order", "### 3. Handle Webhook Notifications"},
		{"../README.md", "#### Create Order", "#### Query Order"},
		{"../README.md", "#### Create Subscription", "#### Query Subscription"},
		{"../README_CN.md", "### 2. 创建支付订单", "### 3. 处理 Webhook 通知"},
		{"../README_CN.md", "#### 创建订单", "#### 查询订单"},
		{"../README_CN.md", "#### 创建订阅", "#### 查询订阅"},
	}

	for _, tt := range tests {
		content, err := os.ReadFile(tt.path)
		if err != nil {
			t.Fatalf("read %s: %v", tt.path, err)
		}
		start := strings.Index(string(content), tt.startHeading)
		end := strings.Index(string(content), tt.endHeading)
		if start < 0 || end <= start {
			t.Fatalf("find README section %q in %s", tt.startHeading, tt.path)
		}
		if !strings.Contains(string(content)[start:end], "UserEmail:") {
			t.Errorf("%s section %q omits required UserEmail", tt.path, tt.startHeading)
		}
	}
}

func TestReadmeDemoOffline_PublicInquiryFields(t *testing.T) {
	client, transport := newOfflineDemoClient(t, map[string]interface{}{
		"subscriptionInfo": map[string]interface{}{"merchantRequest": "sub-req", "subscriptionEvent": "PERIOD_CHARGE"},
		"paymentInfo":      map[string]interface{}{"setupFutureUsage": false},
	})
	ctx := context.Background()
	inquiry, err := client.Order().Inquiry(ctx, &order.InquiryOrderParams{AcquiringOrderID: "order-id"}, nil)
	if err != nil || !inquiry.IsSuccess() {
		t.Fatalf("order inquiry failed: err=%v response=%+v", err, inquiry)
	}
	data := inquiry.GetData()
	if data.SubscriptionInfo == nil || data.SubscriptionInfo.MerchantRequest != "sub-req" ||
		data.SubscriptionInfo.SubscriptionEvent != "PERIOD_CHARGE" {
		t.Fatalf("subscription info not decoded: %+v", data.SubscriptionInfo)
	}
	if data.PaymentInfo == nil || data.PaymentInfo.SetupFutureUsage == nil || *data.PaymentInfo.SetupFutureUsage {
		t.Fatalf("setupFutureUsage false not decoded: %+v", data.PaymentInfo)
	}

	transport.data = map[string]interface{}{
		"paymentDetails": []map[string]interface{}{{"acquiringOrderId": "legacy-order"}, {
			"topupDetails":     []map[string]interface{}{{"topupRequest": "topup"}},
			"repaymentDetails": []map[string]interface{}{{"requestId": "repay"}},
		}},
	}
	subscriptionInquiry, err := client.Subscription().Inquiry(ctx, &subscription.InquirySubscriptionParams{
		SubscriptionID: "sub", PaymentDetails: 1,
	}, nil)
	if err != nil || !subscriptionInquiry.IsSuccess() {
		t.Fatalf("subscription inquiry failed: err=%v response=%+v", err, subscriptionInquiry)
	}
	periods := subscriptionInquiry.GetData().PaymentDetails
	if len(periods) != 2 {
		t.Fatalf("expected both subscription payment details, got %+v", periods)
	}
	legacyPeriods := map[subscription.PaymentDetail]bool{{AcquiringOrderID: "legacy-order"}: true}
	if !legacyPeriods[periods[0]] {
		t.Fatalf("legacy subscription payment detail changed: %+v", periods[0])
	}
	topupDetails, repaymentDetails := periods[1].TopupDetails, periods[1].RepaymentDetails
	if topupDetails == nil || repaymentDetails == nil || len(*topupDetails) != 1 || len(*repaymentDetails) != 1 ||
		(*topupDetails)[0].TopupRequest != "topup" || (*repaymentDetails)[0].RequestID != "repay" {
		t.Fatalf("subscription payment details not decoded: %+v", periods)
	}

}

func TestReadmeDemoOffline_CoreAPIUsageCompilesAndRuns(t *testing.T) {
	client, transport := newOfflineDemoClient(t, nil)
	ctx := context.Background()

	orderCreate, err := client.Order().Create(ctx, &order.CreateOrderParams{
		PaymentRequestID: "REQ-123",
		MerchantOrderID:  "ORDER-123",
		OrderAmount:      "99.99",
		OrderCurrency:    "USD",
		OrderDescription: "Premium Plan",
		NotifyURL:        "https://example.com/webhook",
		UserInfo: &order.UserInfo{
			UserID:    "USER-123",
			UserEmail: "user@example.com",
		},
		PaymentInfo: &order.PaymentInfo{ProductName: "ONE_TIME_PAYMENT"},
	}, nil)
	if err != nil || !orderCreate.IsSuccess() {
		t.Fatalf("README order create failed: err=%v, response=%+v", err, orderCreate)
	}

	orderInquiry, err := client.Order().Inquiry(ctx, &order.InquiryOrderParams{PaymentRequestID: "REQ-123"}, nil)
	if err != nil || !orderInquiry.IsSuccess() {
		t.Fatalf("README order inquiry failed: err=%v, response=%+v", err, orderInquiry)
	}

	orderCancel, err := client.Order().Cancel(ctx, &order.CancelOrderParams{PaymentRequestID: "REQ-123"}, nil)
	if err != nil || !orderCancel.IsSuccess() {
		t.Fatalf("README order cancel failed: err=%v, response=%+v", err, orderCancel)
	}

	subscriptionCreate, err := client.Subscription().Create(ctx, &subscription.CreateSubscriptionParams{
		SubscriptionRequest:    "SUB-REQ-123",
		MerchantSubscriptionID: "MERCHANT-SUB-123",
		Currency:               "USD",
		Amount:                 "9.99",
		ProductInfo: &subscription.ProductInfo{
			Description:    "Premium Plan",
			PeriodType:     "MONTHLY",
			PeriodInterval: "1",
		},
		UserInfo: &subscription.SubscriptionUserInfo{
			UserID:    "USER-123",
			UserEmail: "user@example.com",
		},
		PaymentInfo: &subscription.SubscriptionPaymentInfo{ProductName: "SUBSCRIPTION"},
		NotifyURL:   "https://example.com/webhook",
	}, nil)
	if err != nil || !subscriptionCreate.IsSuccess() {
		t.Fatalf("README subscription create failed: err=%v, response=%+v", err, subscriptionCreate)
	}

	subscriptionInquiry, err := client.Subscription().Inquiry(ctx, &subscription.InquirySubscriptionParams{
		SubscriptionRequest: "SUB-REQ-123",
	}, nil)
	if err != nil || !subscriptionInquiry.IsSuccess() {
		t.Fatalf("README subscription inquiry failed: err=%v, response=%+v", err, subscriptionInquiry)
	}

	subscriptionCancel, err := client.Subscription().Cancel(ctx, &subscription.CancelSubscriptionParams{
		SubscriptionID: "SUB-123",
	}, nil)
	if err != nil || !subscriptionCancel.IsSuccess() {
		t.Fatalf("README subscription cancel failed: err=%v, response=%+v", err, subscriptionCancel)
	}

	refundInquiry, err := client.Refund().Inquiry(ctx, &refund.InquiryRefundParams{RefundRequestID: "REFUND-123"}, nil)
	if err != nil || !refundInquiry.IsSuccess() {
		t.Fatalf("README refund inquiry failed: err=%v, response=%+v", err, refundInquiry)
	}

	if len(transport.requests) != 7 {
		t.Fatalf("expected 7 README API requests, got %d", len(transport.requests))
	}
}

// recordingTransport mirrors the README "Custom HTTP Transport" demo shape:
// a struct implementing net.HttpTransport via Send(ctx, req).
type recordingTransport struct {
	privateKey      string
	data            map[string]interface{}
	requests        []*net.HttpRequest
	responseCode    string
	responseMessage string
}

func (t *recordingTransport) Send(ctx context.Context, req *net.HttpRequest) (*net.HttpResponse, error) {
	t.requests = append(t.requests, req)
	code := t.responseCode
	if code == "" {
		code = "0"
	}
	message := t.responseMessage
	if message == "" {
		message = "success"
	}
	payload := map[string]interface{}{"code": code, "msg": message}
	if t.data != nil {
		payload["data"] = t.data
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	signature, err := utils.Sign(string(body), t.privateKey)
	if err != nil {
		return nil, err
	}
	return &net.HttpResponse{
		StatusCode: 200,
		Headers:    map[string]string{"X-SIGNATURE": signature},
		Body:       body,
	}, nil
}

func TestReadmeDemoOffline_BusinessErrorRemainsAPIResponse(t *testing.T) {
	client, transport := newOfflineDemoClient(t, nil)
	transport.responseCode = "A0003"
	transport.responseMessage = "Parameter validation failed ( userEmail )"

	resp, err := client.Order().Create(context.Background(), &order.CreateOrderParams{
		PaymentRequestID: "REQ-ERROR",
		MerchantOrderID:  "ORDER-ERROR",
		OrderAmount:      "99.99",
		OrderCurrency:    "USD",
		OrderDescription: "Error handling example",
		NotifyURL:        "https://example.com/webhook",
		UserInfo: &order.UserInfo{
			UserID:    "USER-123",
			UserEmail: "user@example.com",
		},
		PaymentInfo: &order.PaymentInfo{ProductName: "ONE_TIME_PAYMENT"},
	}, nil)
	if err != nil {
		t.Fatalf("business error returned Go error: %v", err)
	}
	if resp == nil || resp.IsSuccess() {
		t.Fatalf("expected unsuccessful API response, got %+v", resp)
	}
	if resp.GetCode() != "A0003" || resp.GetMessage() != transport.responseMessage {
		t.Fatalf("business error was not preserved: code=%s, msg=%s", resp.GetCode(), resp.GetMessage())
	}
}

func TestReadmeDemoOffline_ResponseSignatureFailureReturnsS0004(t *testing.T) {
	client, transport := newOfflineDemoClient(t, nil)
	otherKeyPair, err := utils.GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate mismatched response key pair: %v", err)
	}
	transport.privateKey = otherKeyPair.PrivateKey

	resp, err := client.Order().Create(context.Background(), &order.CreateOrderParams{
		PaymentRequestID: "REQ-SIGNATURE",
		MerchantOrderID:  "ORDER-SIGNATURE",
		OrderAmount:      "99.99",
		OrderCurrency:    "USD",
		OrderDescription: "Signature handling example",
		NotifyURL:        "https://example.com/webhook",
		UserInfo: &order.UserInfo{
			UserID:    "USER-123",
			UserEmail: "user@example.com",
		},
		PaymentInfo: &order.PaymentInfo{ProductName: "ONE_TIME_PAYMENT"},
	}, nil)
	if resp != nil {
		t.Fatalf("expected no API response after signature failure, got %+v", resp)
	}
	waffoErr, ok := err.(*waffoErrors.WaffoError)
	if !ok {
		t.Fatalf("expected WaffoError, got %T: %v", err, err)
	}
	if waffoErr.ErrorCode != waffoErrors.CodeVerificationFailed {
		t.Fatalf("expected %s, got %s", waffoErrors.CodeVerificationFailed, waffoErr.ErrorCode)
	}
}

func (t *recordingTransport) sentBody(tb testing.TB) map[string]interface{} {
	tb.Helper()
	if len(t.requests) == 0 {
		tb.Fatal("no request was sent through the custom transport")
	}
	var body map[string]interface{}
	if err := json.Unmarshal(t.requests[len(t.requests)-1].Body, &body); err != nil {
		tb.Fatalf("request body is not valid JSON: %v", err)
	}
	return body
}

func newOfflineDemoClient(t *testing.T, data map[string]interface{}) (*waffo.Waffo, *recordingTransport) {
	t.Helper()
	keyPair, err := utils.GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate key pair failed: %v", err)
	}
	transport := &recordingTransport{privateKey: keyPair.PrivateKey, data: data}

	// Mirrors the README custom transport demo: CustomTransport(...) on the builder.
	cfg, err := config.NewConfigBuilder().
		APIKey("your-api-key").
		PrivateKey(keyPair.PrivateKey).
		WaffoPublicKey(keyPair.PublicKey).
		MerchantID("your-merchant-id").
		Environment(config.Sandbox).
		CustomTransport(transport).
		Build()
	if err != nil {
		t.Fatalf("build config failed: %v", err)
	}
	return waffo.New(cfg), transport
}

func TestReadmeDemoOffline_CustomTransportIsUsedByTheClient(t *testing.T) {
	client, transport := newOfflineDemoClient(t, nil)

	resp, err := client.Order().Inquiry(context.Background(), &order.InquiryOrderParams{
		PaymentRequestID: "req_readme_demo",
	}, nil)
	if err != nil {
		t.Fatalf("inquiry through custom transport failed: %v", err)
	}
	if !resp.IsSuccess() {
		t.Fatalf("inquiry failed: code=%s, msg=%s", resp.GetCode(), resp.GetMessage())
	}
	if len(transport.requests) != 1 {
		t.Fatalf("expected 1 request through custom transport, got %d", len(transport.requests))
	}
}

func TestReadmeDemoOffline_CaptureOrder(t *testing.T) {
	client, transport := newOfflineDemoClient(t, map[string]interface{}{
		"orderStatus": "PAY_SUCCESS",
	})

	resp, err := client.Order().Capture(context.Background(), &order.CaptureOrderParams{
		AcquiringOrderID: "acquiring_order_id",
		CaptureAmount:    "100.00",
	}, nil)
	if err != nil {
		t.Fatalf("capture failed: acquiringOrderId=acquiring_order_id, err=%v", err)
	}
	if !resp.IsSuccess() {
		t.Fatalf("capture failed: acquiringOrderId=acquiring_order_id, code=%s, msg=%s, data=%+v",
			resp.GetCode(), resp.GetMessage(), resp.GetData())
	}
	if got := resp.GetData().OrderStatus; got != "PAY_SUCCESS" {
		t.Fatalf("unexpected order status: %s", got)
	}

	body := transport.sentBody(t)
	if body["captureAmount"] != "100.00" {
		t.Fatalf("captureAmount not sent: %v", body["captureAmount"])
	}
	// The README documents CaptureRequestedAt auto-injection when not provided.
	if _, ok := body["captureRequestedAt"]; !ok {
		t.Fatal("captureRequestedAt was not auto-injected")
	}
}

func TestReadmeDemoOffline_ResumeSubscription(t *testing.T) {
	client, transport := newOfflineDemoClient(t, map[string]interface{}{
		"subscriptionId": "S-1", "merchantSubscriptionId": "MS-1",
		"subscriptionRequest": "REQ-1", "subscriptionStatus": "ACTIVE",
	})
	resp, err := client.Subscription().Resume(context.Background(), &subscription.ResumeSubscriptionParams{
		SubscriptionID: "S-1",
	}, nil)
	if err != nil || !resp.IsSuccess() {
		t.Fatalf("resume S-1 failed: err=%v response=%+v", err, resp)
	}
	data := resp.GetData()
	if data == nil || data.SubscriptionID != "S-1" || data.MerchantSubscriptionID != "MS-1" ||
		data.SubscriptionRequest != "REQ-1" || data.SubscriptionStatus != "ACTIVE" {
		t.Fatalf("unexpected resume response: %+v", data)
	}
	body := transport.sentBody(t)
	req := transport.requests[0]
	if req.Method != "POST" || req.URL != config.Sandbox.BaseURL()+"/subscription/resume" ||
		len(body) != 2 || body["subscriptionId"] != "S-1" || body["merchantId"] != "your-merchant-id" {
		t.Fatalf("unexpected resume request: %s %s %v", req.Method, req.URL, body)
	}
	if !utils.Verify(string(req.Body), req.Headers["X-SIGNATURE"], client.GetConfig().WaffoPublicKey) {
		t.Fatal("invalid resume request signature for S-1")
	}
	opts := config.NewRequestOptions().WithConnectTimeout(2300).WithReadTimeout(4500)
	resp, err = client.Subscription().Resume(context.Background(), &subscription.ResumeSubscriptionParams{
		SubscriptionID: "S-1", MerchantID: "explicit-merchant",
	}, opts)
	if err != nil || !resp.IsSuccess() || len(transport.requests) != 2 {
		t.Fatalf("repeat resume S-1 failed: err=%v response=%+v requests=%d", err, resp, len(transport.requests))
	}
	req = transport.requests[1]
	if req.ConnectTimeout != 2300 || req.ReadTimeout != 4500 || transport.sentBody(t)["merchantId"] != "explicit-merchant" {
		t.Fatal("resume must preserve the explicit merchant and request timeouts")
	}
}

func TestReadmeDemoOffline_MultiplePaymentTokens(t *testing.T) {
	client, transport := newOfflineDemoClient(t, nil)
	ctx := context.Background()
	const tokens = "token-D,token-B,token-C,token-A"
	restrict := false
	for _, tc := range []struct {
		name     string
		restrict *bool
		mode     string
	}{
		{"CIT", &restrict, ""},
		{"MIT", nil, "unscheduled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payment := &order.PaymentInfo{
				ProductName: "ONE_TIME_PAYMENT", UserPaymentAccessToken: tokens,
				RestrictAccessToken: tc.restrict, MerchantInitiatedMode: tc.mode,
			}
			transport.data = nil
			resp, err := client.Order().Create(ctx, &order.CreateOrderParams{
				PaymentRequestID: "REQ-" + tc.name, MerchantOrderID: "ORDER-" + tc.name,
				OrderCurrency: "USD", OrderAmount: "10.00", OrderDescription: "Multi-token payment",
				NotifyURL:   "https://example.com/webhook",
				UserInfo:    &order.UserInfo{UserID: "user", UserEmail: "user@example.com", UserTerminal: "WEB"},
				PaymentInfo: payment,
			}, nil)
			if err != nil || !resp.IsSuccess() {
				t.Fatalf("create failed: err=%v response=%+v", err, resp)
			}
			want := map[string]interface{}{"productName": "ONE_TIME_PAYMENT", "userPaymentAccessToken": tokens}
			if tc.restrict != nil {
				want["restrictAccessToken"] = false
			}
			if tc.mode != "" {
				want["merchantInitiatedMode"] = tc.mode
			}
			if sent := transport.sentBody(t)["paymentInfo"]; !reflect.DeepEqual(sent, want) {
				t.Fatalf("unexpected paymentInfo: %v", sent)
			}

			// Inquiry returns only the selected token.
			want["userPaymentAccessToken"] = "token-B"
			transport.data = map[string]interface{}{"paymentInfo": want}
			inquiry, err := client.Order().Inquiry(ctx, &order.InquiryOrderParams{PaymentRequestID: "REQ-" + tc.name}, nil)
			if err != nil || !inquiry.IsSuccess() || inquiry.GetData() == nil {
				t.Fatalf("inquiry failed: err=%v response=%+v", err, inquiry)
			}
			selected := *payment
			selected.UserPaymentAccessToken = "token-B"
			if got := inquiry.GetData().PaymentInfo; !reflect.DeepEqual(got, &selected) {
				t.Fatalf("unexpected inquiry paymentInfo: %+v", got)
			}
		})
	}
}

func TestReadmeDemoOffline_UpdateSubscription(t *testing.T) {
	client, transport := newOfflineDemoClient(t, map[string]interface{}{
		"previousAmount":      "99.00",
		"newAmount":           "129.00",
		"nextEffectivePeriod": "2",
		"topupInfo": map[string]interface{}{
			"acquiringOrderId": "A_TOPUP_001",
			"topupStatus":      "AUTHORIZATION_REQUIRED",
		},
	})

	resp, err := client.Subscription().Update(context.Background(), &subscription.UpdateSubscriptionParams{
		SubscriptionID: "subscription_id",
		Amount:         "129.00",
		ProductInfo: &subscription.UpdateProductInfo{
			TrialPeriodAmount: "0",
			ScheduledAmounts: []subscription.ScheduledAmount{
				{Period: "2", Amount: "99.00"},
				{Period: "3", Amount: "129.00"},
			},
		},
		TopupInfo: &subscription.SubscriptionUpdateTopupInfo{
			TopupRequest:   "mimo-topup-001",
			TopupAmount:    "30.00",
			Description:    "Seat add-on 3 seats",
			OrderExpiredAt: "2030-01-01T00:00:00Z",
		},
	}, nil)
	if err != nil {
		t.Fatalf("update failed: subscriptionId=subscription_id, err=%v", err)
	}
	if !resp.IsSuccess() {
		t.Fatalf("update failed: subscriptionId=subscription_id, code=%s, msg=%s, data=%+v",
			resp.GetCode(), resp.GetMessage(), resp.GetData())
	}

	data := resp.GetData()
	if data.PreviousAmount != "99.00" || data.NewAmount != "129.00" || data.NextEffectivePeriod != "2" {
		t.Fatalf("unexpected update data: %+v", data)
	}
	if data.TopupInfo == nil || data.TopupInfo.AcquiringOrderID != "A_TOPUP_001" ||
		data.TopupInfo.TopupStatus != "AUTHORIZATION_REQUIRED" {
		t.Fatalf("unexpected topup data: %+v", data.TopupInfo)
	}

	body := transport.sentBody(t)
	productInfo, ok := body["productInfo"].(map[string]interface{})
	if !ok {
		t.Fatalf("productInfo not sent: %v", body["productInfo"])
	}
	scheduled, ok := productInfo["scheduledAmounts"].([]interface{})
	if !ok || len(scheduled) != 2 {
		t.Fatalf("scheduledAmounts not sent as documented: %v", productInfo["scheduledAmounts"])
	}
	topupInfo, ok := body["topupInfo"].(map[string]interface{})
	if !ok || topupInfo["topupRequest"] != "mimo-topup-001" || topupInfo["topupAmount"] != "30.00" {
		t.Fatalf("topupInfo not sent as documented: %v", body["topupInfo"])
	}
}

func TestReadmeDemoOffline_CustomEvent(t *testing.T) {
	keys, err := utils.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.NewConfigBuilder().APIKey("readme-test").PrivateKey(keys.PrivateKey).
		WaffoPublicKey(keys.PublicKey).Environment(config.Sandbox).Build()
	if err != nil {
		t.Fatal(err)
	}
	var received map[string]interface{}
	handler, err := core.NewWebhookHandler(cfg).OnEvent("EXAMPLE_CUSTOM_NOTIFICATION", func(raw json.RawMessage) error {
		return json.Unmarshal(raw, &received)
	})
	if err != nil {
		t.Fatal(err)
	}
	body := `{"eventType":"EXAMPLE_CUSTOM_NOTIFICATION","result":{"id":"demo"}}`
	signature, err := utils.Sign(body, keys.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	result := handler.HandleWebhook(body, signature)
	if !result.Success || received["eventType"] != "EXAMPLE_CUSTOM_NOTIFICATION" {
		t.Fatalf("custom event example failed: result=%+v received=%v", result, received)
	}
	if result.ResponseBody != `{"message":"success"}` || !utils.Verify(result.ResponseBody, result.ResponseSignature, keys.PublicKey) {
		t.Fatal("invalid signed example response")
	}
}

func TestReadmeDemoOffline_WalletInquiry(t *testing.T) {
	client, transport := newOfflineDemoClient(t, map[string]interface{}{
		"paymentOptions": []interface{}{
			map[string]interface{}{"network": "eip155:8453", "asset": "base-token", "payTo": "base-address", "decimals": 6},
			map[string]interface{}{"network": "eip155:4217", "asset": "tempo-token", "payTo": "tempo-address", "decimals": 0},
		},
	})
	resp, err := client.Wallet().Inquiry(context.Background(), &wallet.WalletInquiryParams{
		PaymentRequestID: "wallet-demo", OrderCurrency: "USDC",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !resp.IsSuccess() || resp.GetData() == nil {
		t.Fatalf("wallet-demo: %+v", resp)
	}
	if len(resp.GetData().PaymentOptions) != 2 {
		t.Fatalf("options lost: %+v", resp.GetData())
	}
	for _, option := range resp.GetData().PaymentOptions {
		if option.Network == "" || option.Asset == "" || option.PayTo == "" || option.Decimals == nil {
			t.Fatalf("fixture fields lost: %+v", option)
		}
	}
	if *resp.GetData().PaymentOptions[1].Decimals != 0 {
		t.Fatal("zero decimals changed")
	}
	if transport.sentBody(t)["merchantInfo"].(map[string]interface{})["merchantId"] != "your-merchant-id" {
		t.Fatal("merchant not injected")
	}
}
