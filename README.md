# Waffo Go SDK

<!-- Synced with waffo-sdk/README.md @ commit 990c7d1 -->

**English** | [中文](README_CN.md)

[![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official Go SDK for [Waffo Payment Platform](https://www.waffo.com), providing one-stop global payment solutions for AI products, SaaS services, and more.

## Introduction

### Core Features

- **Global Payments**: Support for credit cards, debit cards, e-wallets, virtual accounts, and more payment methods covering mainstream global payment channels
- **Subscription Management**: Complete subscription lifecycle management with trial periods, recurring billing, and subscription upgrades/downgrades
- **Refund Processing**: Flexible full/partial refund capabilities with refund status tracking
- **Webhook Notifications**: Real-time payment result push notifications for payments, refunds, subscription status changes, and more
- **Security & Reliability**: PCI DSS certified, RSA signature verification, enforced TLS 1.2+ encryption

### Use Cases

| Scenario | Description |
|----------|-------------|
| **AI Products** | ChatGPT-like applications, AI writing tools, AI image generation with usage-based billing or subscriptions |
| **SaaS Services** | Enterprise software subscriptions, online collaboration tools, cloud services with periodic payments |
| **Content Platforms** | Membership subscriptions, paid content, tipping scenarios |

## Table of Contents

- [Requirements](#requirements)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
  - [Framework Integration](#framework-integration)
- [API Usage](#api-usage)
  - [Order Management](#order-management)
  - [Subscription Management](#subscription-management)
  - [Refund Query](#refund-query)
  - [Merchant Configuration](#merchant-configuration)
- [Webhook Handling](#webhook-handling)
- [Advanced Configuration](#advanced-configuration)
  - [Custom HTTP Transport](#custom-http-transport)
  - [TLS Security Configuration](#tls-security-configuration)
- [Error Handling](#error-handling)
- [Testing](#testing)
  - [Unit Tests](#unit-tests)
  - [E2E Tests](#e2e-tests)
- [Support](#support)
- [License](#license)
- [Payment Method Types](#payment-method-types)
- [Handling New API Fields (ExtraParams)](#handling-new-api-fields-extraparams)
- [Open Business Values and Custom Events](#open-business-values-and-custom-events)

## Requirements

- Go 1.20+
- No external dependencies (uses standard library only)

### Version Compatibility

| Go Version | Support Status |
|------------|----------------|
| 1.22.x | ✅ Fully Supported |
| 1.21.x | ✅ Fully Supported (Recommended) |
| 1.20.x | ✅ Fully Supported |
| < 1.20 | ❌ Not Supported |

## Installation

```bash
go get github.com/waffo-com/waffo-go/v2
```

## Quick Start

### 1. Initialize the SDK

```go
package main

import (
    "log"

    "github.com/waffo-com/waffo-go/v2"
    "github.com/waffo-com/waffo-go/v2/config"
)

func main() {
    cfg, err := config.NewConfigBuilder().
        APIKey("your-api-key").
        PrivateKey("your-base64-encoded-private-key").
        WaffoPublicKey("waffo-public-key").           // From Waffo Dashboard
        MerchantID("your-merchant-id").               // Auto-injected into requests
        Environment(config.Sandbox).                   // Sandbox or Production
        Build()
    if err != nil {
        log.Fatal(err)
    }

    client := waffo.New(cfg)
    _ = client // Use client to call the APIs shown below
}
```

### 2. Create a Payment Order

```go
import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/waffo-com/waffo-go/v2/types/order"
)

ctx := context.Background()

// Generate idempotency key (max 32 chars)
paymentRequestID := fmt.Sprintf("%032x", time.Now().UnixNano())
// Important: Persist this ID to database for retry and query

resp, err := client.Order().Create(ctx, &order.CreateOrderParams{
    PaymentRequestID: paymentRequestID,
    MerchantOrderID:  fmt.Sprintf("ORDER_%d", time.Now().UnixMilli()),
    OrderCurrency:    "HKD",
    OrderAmount:      "100.00",
    OrderDescription: "Test Product",
    NotifyURL:        "https://your-site.com/webhook",
    UserInfo: &order.UserInfo{
        UserID:       "user_123",
        UserEmail:    "user@example.com",
        UserTerminal: "WEB",
    },
    PaymentInfo: &order.PaymentInfo{
        ProductName: "ONE_TIME_PAYMENT",
    },
    GoodsInfo: &order.GoodsInfo{
        GoodsURL: "https://your-site.com/product/001",
    },
}, nil)

if err != nil {
    log.Fatal(err)
}

if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("Redirect URL: %s\n", data.FetchRedirectURL())
    fmt.Printf("Acquiring Order ID: %s\n", data.AcquiringOrderID)
} else {
    fmt.Printf("Error: %s - %s\n", resp.GetCode(), resp.GetMessage())
}
```

### 3. Handle Webhook Notifications

```go
import (
    "fmt"
    "io"
    "net/http"

    "github.com/waffo-com/waffo-go/v2"
    "github.com/waffo-com/waffo-go/v2/core"
)

func webhookHandler(client *waffo.Waffo) http.HandlerFunc {
    handler := client.Webhook().
        OnPayment(func(n *core.PaymentNotification) {
            if n.Result != nil {
                fmt.Printf("Payment %s: %s\n", n.Result.AcquiringOrderID, n.Result.OrderStatus)
            }
        }).
        OnRefund(func(n *core.RefundNotification) {
            if n.Result != nil {
                fmt.Printf("Refund %s: %s\n", n.Result.RefundRequestID, n.Result.RefundStatus)
            }
        })

    return func(w http.ResponseWriter, r *http.Request) {
        body, _ := io.ReadAll(r.Body)
        signature := r.Header.Get("X-SIGNATURE")

        result := handler.HandleWebhook(string(body), signature)

        if result.Success {
            responseBody, responseSig := handler.BuildSuccessResponse()
            w.Header().Set("X-SIGNATURE", responseSig)
            _, _ = w.Write([]byte(responseBody))
        } else {
            responseBody, responseSig := handler.BuildFailedResponse(result.Error)
            w.Header().Set("X-SIGNATURE", responseSig)
            w.WriteHeader(http.StatusBadRequest)
            _, _ = w.Write([]byte(responseBody))
        }
    }
}
```

## Configuration

### Configuration Options

| Option | Type | Required | Default | Description |
|--------|------|----------|---------|-------------|
| `APIKey` | `string` | ✅ | - | API key from Waffo Dashboard |
| `PrivateKey` | `string` | ✅ | - | Base64-encoded PKCS#8 private key |
| `WaffoPublicKey` | `string` | ✅ | - | Base64-encoded X.509 public key from Waffo |
| `MerchantID` | `string` | ❌ | - | Merchant ID for auto-injection |
| `Environment` | `Environment` | ❌ | `Sandbox` | `Sandbox` or `Production` |
| `ConnectTimeout` | `int64` | ❌ | `10000` | Connection timeout in milliseconds |
| `ReadTimeout` | `int64` | ❌ | `30000` | Read timeout in milliseconds |

### Environment Variables

```go
// Initialize from environment variables
client, err := waffo.FromEnv()
```

| Variable | Description |
|----------|-------------|
| `WAFFO_API_KEY` | API key (required) |
| `WAFFO_PRIVATE_KEY` | Private key in Base64 (required) |
| `WAFFO_PUBLIC_KEY` | Waffo's public key in Base64 (required) |
| `WAFFO_ENVIRONMENT` | `SANDBOX` or `PRODUCTION` (default: SANDBOX) |
| `WAFFO_MERCHANT_ID` | Merchant ID (optional) |

### Framework Integration

#### Gin

```go
import (
    "io"
    "net/http"

    "github.com/waffo-com/waffo-go/v2"
    "github.com/waffo-com/waffo-go/v2/core"
    "github.com/gin-gonic/gin"
)

func setupRoutes(r *gin.Engine, waffoClient *waffo.Waffo) {
    handler := waffoClient.Webhook().
        OnPayment(func(n *core.PaymentNotification) {
            // Process payment notification
        })

    r.POST("/webhook/waffo", func(c *gin.Context) {
        body, _ := io.ReadAll(c.Request.Body)
        signature := c.GetHeader("X-SIGNATURE")

        result := handler.HandleWebhook(string(body), signature)

        if result.Success {
            responseBody, responseSig := handler.BuildSuccessResponse()
            c.Header("X-SIGNATURE", responseSig)
            c.String(http.StatusOK, responseBody)
        } else {
            responseBody, responseSig := handler.BuildFailedResponse(result.Error)
            c.Header("X-SIGNATURE", responseSig)
            c.String(http.StatusBadRequest, responseBody)
        }
    })
}
```

#### Echo

```go
import (
    "io"
    "net/http"

    "github.com/waffo-com/waffo-go/v2"
    "github.com/waffo-com/waffo-go/v2/core"
    "github.com/labstack/echo/v4"
)

func setupRoutes(e *echo.Echo, waffoClient *waffo.Waffo) {
    handler := waffoClient.Webhook().
        OnPayment(func(n *core.PaymentNotification) {
            // Process payment notification
        })

    e.POST("/webhook/waffo", func(c echo.Context) error {
        body, _ := io.ReadAll(c.Request().Body)
        signature := c.Request().Header.Get("X-SIGNATURE")

        result := handler.HandleWebhook(string(body), signature)

        if result.Success {
            responseBody, responseSig := handler.BuildSuccessResponse()
            c.Response().Header().Set("X-SIGNATURE", responseSig)
            return c.String(http.StatusOK, responseBody)
        }
        responseBody, responseSig := handler.BuildFailedResponse(result.Error)
        c.Response().Header().Set("X-SIGNATURE", responseSig)
        return c.String(http.StatusBadRequest, responseBody)
    })
}
```

#### Fiber

```go
import (
    "github.com/waffo-com/waffo-go/v2"
    "github.com/waffo-com/waffo-go/v2/core"
    "github.com/gofiber/fiber/v2"
)

func setupRoutes(app *fiber.App, waffoClient *waffo.Waffo) {
    handler := waffoClient.Webhook().
        OnPayment(func(n *core.PaymentNotification) {
            // Process payment notification
        })

    app.Post("/webhook/waffo", func(c *fiber.Ctx) error {
        body := c.Body()
        signature := c.Get("X-SIGNATURE")

        result := handler.HandleWebhook(string(body), signature)

        if result.Success {
            responseBody, responseSig := handler.BuildSuccessResponse()
            c.Set("X-SIGNATURE", responseSig)
            return c.SendString(responseBody)
        }
        responseBody, responseSig := handler.BuildFailedResponse(result.Error)
        c.Set("X-SIGNATURE", responseSig)
        return c.Status(fiber.StatusBadRequest).SendString(responseBody)
    })
}
```

## API Usage

### Order Management

#### Create Order

```go
resp, err := client.Order().Create(ctx, &order.CreateOrderParams{
    MerchantOrderID:  "ORDER-123",
    PaymentRequestID: "REQ-123",
    OrderAmount:      "99.99",
    OrderCurrency:    "USD",
    OrderDescription: "Premium Plan",
    NotifyURL:        "https://example.com/webhook",
    UserInfo: &order.UserInfo{
        UserID:    "USER-123",
        UserEmail: "user@example.com",
    },
    PaymentInfo: &order.PaymentInfo{
        ProductName: "ONE_TIME_PAYMENT",
    },
}, nil)
```

<!-- sdk-sync:start:Pay%20with%20Multiple%20Tokens -->
#### Pay with Multiple Tokens

Use either `cit` or `mit` as `paymentInfo` in the order creation example. For `ONE_TIME_PAYMENT`, pass 1–4 comma-separated tokens in priority order, up to 512 characters in total.

- For a customer-initiated payment (CIT), the cashier offers only the supplied cards by default. Setting `restrictAccessToken` to `false` lists them first and allows other payment methods.
- For a merchant-initiated transaction (MIT), this example uses an unscheduled charge. Send one order request. Waffo tries the tokens in order and ignores the restriction flag.

```go
tokens := "token-A,token-B"
restrict := false
cit := &order.PaymentInfo{
    ProductName: "ONE_TIME_PAYMENT", UserPaymentAccessToken: tokens, RestrictAccessToken: &restrict,
}
mit := &order.PaymentInfo{
    ProductName: "ONE_TIME_PAYMENT", UserPaymentAccessToken: tokens, MerchantInitiatedMode: "unscheduled",
}
```
<!-- sdk-sync:end:Pay%20with%20Multiple%20Tokens -->

#### Query Order

```go
resp, err := client.Order().Inquiry(ctx, &order.InquiryOrderParams{
    PaymentRequestID: "REQ-123",
}, nil)

if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("Order Status: %s\n", data.OrderStatus)
}
```

#### Cancel Order

```go
resp, err := client.Order().Cancel(ctx, &order.CancelOrderParams{
    PaymentRequestID: "REQ-123",
}, nil)
```

### Subscription Management

#### Create Subscription

```go
resp, err := client.Subscription().Create(ctx, &subscription.CreateSubscriptionParams{
    SubscriptionRequest:    "SUB-REQ-123",
    MerchantSubscriptionID: "MERCHANT-SUB-123",
    Amount:                 "9.99",
    Currency:               "USD",
    ProductInfo: &subscription.ProductInfo{
        Description:    "Premium Plan",
        PeriodType:     "MONTHLY",
        PeriodInterval: "1",
    },
    UserInfo: &subscription.SubscriptionUserInfo{
        UserID:    "USER-123",
        UserEmail: "user@example.com",
    },
    PaymentInfo: &subscription.SubscriptionPaymentInfo{
        ProductName: "SUBSCRIPTION",
    },
    NotifyURL: "https://example.com/webhook",
}, nil)
```

#### Query Subscription

```go
resp, err := client.Subscription().Inquiry(ctx, &subscription.InquirySubscriptionParams{
    SubscriptionRequest: "SUB-REQ-123",
}, nil)
```

#### Cancel Subscription

```go
resp, err := client.Subscription().Cancel(ctx, &subscription.CancelSubscriptionParams{
    SubscriptionID: "SUB-123",
}, nil)
```

<!-- sdk-sync:start:Subscription%20Change%20(Upgrade%2FDowngrade) -->
### Subscription Change (Upgrade/Downgrade)

Change an existing subscription to a new plan (upgrade or downgrade).

#### Change Subscription

```go
import (
    "errors"

    waffoErrors "github.com/waffo-com/waffo-go/v2/errors"
)

// New subscription request ID for the change
subscriptionRequest := fmt.Sprintf("%032x", time.Now().UnixNano())
originSubscriptionRequest := "original-subscription-request-id"

resp, err := client.Subscription().Change(ctx, &subscription.ChangeSubscriptionParams{
    SubscriptionRequest:       subscriptionRequest,
    OriginSubscriptionRequest: originSubscriptionRequest,
    RemainingAmount:           "50.00", // Remaining value from original subscription
    Currency:                  "HKD",
    RequestedAt:               time.Now().UTC().Format(time.RFC3339),
    NotifyURL:                 "https://your-site.com/webhook/subscription",
    ProductInfoList: []subscription.SubscriptionChangeProductInfo{
        {
            Description:    "Annual Premium Subscription (12 months)",
            PeriodType:     "MONTHLY",
            PeriodInterval: "12",
            Amount:         "999.00",
        },
    },
    UserInfo: &subscription.SubscriptionUserInfo{
        UserID:    "user_123",
        UserEmail: "user@example.com",
    },
    GoodsInfo: &subscription.SubscriptionGoodsInfo{
        GoodsID:   "GOODS_PREMIUM",
        GoodsName: "Premium Plan",
    },
    PaymentInfo: &subscription.SubscriptionPaymentInfo{
        ProductName: "SUBSCRIPTION",
    },
    MerchantInfo: &subscription.SubscriptionMerchantInfo{},
    // Optional fields
    MerchantSubscriptionID:    fmt.Sprintf("MSUB_UPGRADE_%d", time.Now().UnixMilli()),
    SuccessRedirectURL:        "https://your-site.com/subscription/upgrade/success",
    FailedRedirectURL:         "https://your-site.com/subscription/upgrade/failed",
    CancelRedirectURL:         "https://your-site.com/subscription/upgrade/cancel",
    SubscriptionManagementURL: "https://your-site.com/subscription/manage",
}, nil)

if err != nil {
    var unknownErr *waffoErrors.WaffoUnknownStatusError
    if errors.As(err, &unknownErr) {
        // Status unknown - DO NOT assume failure! User may have completed payment
        log.Printf("Unknown status, need to query: %v", unknownErr)

        // Correct handling: Call inquiry API to confirm actual status
        inquiryResp, _ := client.Subscription().ChangeInquiry(ctx, &subscription.ChangeInquiryParams{
            SubscriptionRequest: subscriptionRequest,
        }, nil)
        _ = inquiryResp
        // Or wait for Webhook callback
    } else {
        log.Fatal(err)
    }
} else if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("Change Status: %s\n", data.SubscriptionChangeStatus)
    fmt.Printf("New Subscription ID: %s\n", data.SubscriptionID)

    if data.SubscriptionChangeStatus == "AUTHORIZATION_REQUIRED" {
        // User needs to authorize the change
        fmt.Printf("Redirect user to: %s\n", data.FetchRedirectURL())
    } else if data.SubscriptionChangeStatus == "SUCCESS" {
        // Change completed successfully
        fmt.Println("Subscription upgraded successfully")
    }
}
```

#### Subscription Change Status Values

| Status | Description |
|--------|-------------|
| `IN_PROGRESS` | Change is being processed |
| `AUTHORIZATION_REQUIRED` | User needs to authorize the change (redirect to webUrl) |
| `SUCCESS` | Change completed successfully |
| `CLOSED` | Change was closed (timeout or failed) |

#### Query Subscription Change Status

```go
resp, err := client.Subscription().ChangeInquiry(ctx, &subscription.ChangeInquiryParams{
    SubscriptionRequest: "new-subscription-request-id",
}, nil)
if err != nil {
    log.Fatal(err)
}
if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("Change Status: %s\n", data.SubscriptionChangeStatus)
    fmt.Printf("New Subscription ID: %s\n", data.SubscriptionID)
}
```
<!-- sdk-sync:end:Subscription%20Change%20(Upgrade%2FDowngrade) -->

### Refund Query

```go
resp, err := client.Refund().Inquiry(ctx, &refund.InquiryRefundParams{
    RefundRequestID: "REFUND-123",
}, nil)

if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("Refund Status: %s\n", data.RefundStatus)
}
```

### Merchant Configuration

```go
resp, err := client.MerchantConfig().Inquiry(ctx, &merchant.InquiryMerchantConfigParams{
    // params
}, nil)
```

<!-- sdk-sync:start:Query%20Available%20Payment%20Methods -->
#### Query Available Payment Methods

The `payMethodDetails` response includes the payment method category, supported currency, order amount limits, and refund policy. `currentStatus` can be absent when real-time availability is temporarily unavailable.

```go
import "github.com/waffo-com/waffo-go/v2/types/merchant"

// merchantId is auto-injected from config if MerchantID is set
resp, err := client.PayMethodConfig().Inquiry(ctx, &merchant.InquiryPayMethodConfigParams{}, nil)
if err != nil {
    log.Fatal(err)
}
if resp.IsSuccess() {
    data := resp.GetData()
    for _, detail := range data.PayMethodDetails {
        refundAllowed := "not provided"
        if detail.RefundAllowed != nil {
            refundAllowed = fmt.Sprint(*detail.RefundAllowed)
        }
        fmt.Printf("Payment Method: %s, Type: %s, Country: %s, Currency: %s, Min: %s, Max: %s, Refund policy: %s, Current status: %s\n",
            detail.PayMethodName, detail.PayMethodType, detail.Country, detail.Currency,
            detail.OrderAmountMin, detail.OrderAmountMax, refundAllowed, detail.CurrentStatus)
    }
} else {
    log.Printf("Pay method config inquiry failed: %s - %s", resp.GetCode(), resp.GetMessage())
}
```
<!-- sdk-sync:end:Query%20Available%20Payment%20Methods -->

<!-- sdk-sync:start:Wallet%20Address%20Inquiry%20(x402) -->
### Wallet Address Inquiry (x402)

Inquire all on-chain receiving options for an x402 payment in `paymentOptions`. Each option contains its network, token contract, receiving address and optional token decimals.

```go
import "github.com/waffo-com/waffo-go/v2/types/wallet"

// PaymentRequestID: unique idempotency key; OrderCurrency: Phase 1 supports USDC
// MerchantInfo is auto-injected from config when MerchantID is set
resp, err := client.Wallet().Inquiry(ctx, &wallet.WalletInquiryParams{
    PaymentRequestID: "unique-request-id",
    OrderCurrency:    "USDC",
}, nil)
if err != nil {
    log.Fatal(err)
}
if resp.IsSuccess() {
    if data := resp.GetData(); data != nil {
        for _, option := range data.PaymentOptions {
            fmt.Printf("Network: %s\nAsset: %s\nPay to: %s\n", option.Network, option.Asset, option.PayTo)
            if option.Decimals != nil {
                fmt.Printf("Decimals: %d\n", *option.Decimals)
            }
        }
    }
} else {
    fmt.Printf("Wallet inquiry failed: %s %s\n", resp.GetCode(), resp.GetMessage())
}
```

#### Wallet Inquiry Response Fields

| Field | Description |
|-------|-------------|
| `paymentOptions` | Optional array of receiving options; it may be empty, missing or null |
| `paymentOptions[].network` | Optional CAIP-2 network id, e.g. `eip155:8453` |
| `paymentOptions[].asset` | Optional on-chain token contract address |
| `paymentOptions[].payTo` | Optional Waffo platform receiving wallet address |
| `paymentOptions[].decimals` | Optional int32 token precision; missing/null differs from `0` |

The SDK preserves every option. Select the network explicitly; do not assume the first option is the desired one. All new fields are optional. Empty/missing/null options yield no receiving option. Missing/null decimals must not be treated as zero when calculating atomic units. The response exposes only `paymentOptions`; top-level `network`, `asset`, `payTo` and their typed accessors have been removed. This intentionally changes the public SDK API. These changes are prepared for Java/Node 3.3.0, Go 2.3.0, Python 0.7.0b0 and PHP 0.5.0. Go public imports remain `github.com/waffo-com/waffo-go/v2`. These minor version numbers intentionally include the source-breaking Wallet changes described here; they do not promise backward compatibility for this response model.

Go callers must migrate old field references and keyed/positional literals to `wallet.WalletInquiryData{PaymentOptions: []wallet.PaymentOption{...}}`. The slice also makes `WalletInquiryData` non-comparable: `==`/`!=` and use as map keys no longer compile. Compare the required option fields explicitly. These are breaking public API changes regardless of observed endpoint traffic.
<!-- sdk-sync:end:Wallet%20Address%20Inquiry%20(x402) -->

## Webhook Handling

### Handler Chaining

```go
handler := client.Webhook().
    OnPayment(func(n *core.PaymentNotification) {
        // Handle payment
    }).
    OnRefund(func(n *core.RefundNotification) {
        // Handle refund
    }).
    OnSubscriptionStatus(func(n *core.SubscriptionStatusNotification) {
        // Handle subscription status
    }).
    OnSubscriptionPayment(func(n *core.SubscriptionStatusNotification) {
        // Handle subscription payment
    }).
    OnSubscriptionPeriodChanged(func(n *core.SubscriptionPeriodChangedNotification) {
        // Handle period change
    })
```

<!-- sdk-sync:start:Webhook%20Notification%20Types -->
### Webhook Notification Types

| Event Type | Handler Method | Description |
|------------|----------------|-------------|
| `PAYMENT_NOTIFICATION` | `onPayment()` | Payment result notification (triggered on every payment attempt, including retries) |
| `REFUND_NOTIFICATION` | `onRefund()` | Refund result notification |
| `SUBSCRIPTION_STATUS_NOTIFICATION` | `onSubscriptionStatus()` | Subscription status change notification (triggered when subscription main record status changes) |
| `SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION` | `onSubscriptionPeriodChanged()` | Subscription period change notification (final result of each period) |
| `SUBSCRIPTION_CHANGE_NOTIFICATION` | `onSubscriptionChange()` | Subscription change (upgrade/downgrade) result notification |
| `SUBSCRIPTION_UPDATE_NOTIFICATION` | `onSubscriptionUpdate()` | Subscription price update |
| `SUBSCRIPTION_CANCELLATION_SCHEDULE_NOTIFICATION` | `onSubscriptionCancellationSchedule()` | Cancellation scheduled, rescheduled or revoked |
<!-- sdk-sync:end:Webhook%20Notification%20Types -->

<!-- sdk-sync:start:Subscription%20Notification%20Types%20Explained -->
### Subscription Notification Types Explained

| Notification Type | Trigger Condition | Scope | Includes Retry Events | Typical Use Case |
|-------------------|-------------------|-------|----------------------|------------------|
| `SUBSCRIPTION_STATUS_NOTIFICATION` | Subscription main record status changes | Subscription level | No | Track subscription lifecycle: first payment success activation (ACTIVE), cancellation (MERCHANT_CANCELLED, CHANNEL_CANCELLED), first payment failure close (CLOSE), etc. |
| `SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION` | Subscription period reaches final state | Period level | No (only final result) | Only need final result of each period, no intermediate retry events |
| `SUBSCRIPTION_CHANGE_NOTIFICATION` | Subscription change (upgrade/downgrade) completes | Change request level | No (only final result) | Track subscription change results: SUCCESS or CLOSED |
| `SUBSCRIPTION_UPDATE_NOTIFICATION` | Price updated | Subscription | No | Check the amount separately from upgrades or downgrades |
| `SUBSCRIPTION_CANCELLATION_SCHEDULE_NOTIFICATION` | Cancellation scheduled, rescheduled or revoked | Subscription | No | Check `scheduledCancelAt`, which may be absent after revocation |
| `PAYMENT_NOTIFICATION` | Every payment order | Payment order level | Yes (includes all retries) | Need complete details of every payment attempt, including failure reasons, timestamps, retry details |

The subscription can stay `ACTIVE` when its price or cancellation schedule changes. These events do not invoke the status callback. Existing exact-name registrations still work. The last registration for each event wins. Without a handler the SDK returns a signed failure.

> **Selection Guide**:
> - If you only care about subscription activation/cancellation, use `SUBSCRIPTION_STATUS_NOTIFICATION`
> - If you only care about final renewal result of each period, use `SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION`
> - If you only care about subscription change (upgrade/downgrade) final result, use `SUBSCRIPTION_CHANGE_NOTIFICATION`
> - If you need to track every payment attempt (including retries), use `PAYMENT_NOTIFICATION`

> **Subscription Payment Note**: Each period's payment (including first payment and renewals) triggers `PAYMENT_NOTIFICATION` events. You can get subscription-related info (subscriptionId, period, etc.) from `subscriptionInfo`.

> **Subscription Change (Upgrade/Downgrade) Webhook Note**:
> When a subscription change is processed, the following notifications are triggered:
> - `SUBSCRIPTION_CHANGE_NOTIFICATION`: When subscription change completes (SUCCESS or CLOSED)
> - `SUBSCRIPTION_STATUS_NOTIFICATION`: When original subscription status changes to `MERCHANT_CANCELLED`
> - `SUBSCRIPTION_STATUS_NOTIFICATION`: When new subscription status changes to `ACTIVE`
> - `PAYMENT_NOTIFICATION`: If upgrade requires additional payment (price difference)
<!-- sdk-sync:end:Subscription%20Notification%20Types%20Explained -->

<!-- sdk-sync:start:Webhook%20Notification%20Payload%20Examples -->
### Webhook Notification Payload Examples

Payment results can include `originalAmount` and `mppInfo`. Refund results can include `merchantId`, `merchantUserId` and `subscriptionInfo`. Subscription results can include `scheduledCancelAt` and a `cancelReason` for `PLATFORM_CANCELLED`.

The following examples show the actual payload structure for each notification type.

#### PAYMENT_NOTIFICATION

```json
{
  "eventType": "PAYMENT_NOTIFICATION",
  "result": {
    "acquiringOrderId": "A2026xxxxxxxxxxxxxxxxxxxx",
    "orderStatus": "PAY_SUCCESS",
    "orderAmount": "109.00",
    "orderCurrency": "USD",
    "finalDealAmount": "109.00",
    "userCurrency": "USD",
    "orderDescription": "Sample Product",
    "orderRequestedAt": "2026-02-28T10:05:58.000Z",
    "orderCompletedAt": "2026-02-28T10:06:10.000Z",
    "orderUpdatedAt": "2026-02-28T10:06:10.000Z",
    "refundExpiryAt": "2026-08-26T23:59:59.999Z",
    "userInfo": {
      "userId": "user@example.com",
      "userEmail": "user@example.com"
    },
    "merchantInfo": {
      "merchantId": "YOUR_MERCHANT_ID"
    },
    "goodsInfo": {
      "goodsId": "goods_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "goodsName": "Sample Product"
    },
    "addressInfo": {},
    "paymentInfo": {
      "productName": "SUBSCRIPTION",
      "payMethodType": "CREDITCARD",
      "payMethodName": "CC_VISA",
      "payMethodProperties": "{\"cardToken\":\"CARD_TOKEN_XXXXXXXXXXXXXXXXXXXX\",\"cardTransactionType\":\"CIT\"}",
      "payMethodResponse": "{\"maskCardData\":\"XXXX42****XX4242\"}"
    },
    "subscriptionInfo": {
      "subscriptionId": "SC2026xxxxxxxxxxxxxxxxxxxxxxxxxx",
      "subscriptionRequest": "sub_req_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "merchantRequest": "sub_req_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "period": "1"
    },
    "cancelRedirectUrl": "https://YOUR_DOMAIN/checkout/YOUR_CHECKOUT_ID"
  }
}
```

For x402 stablecoin payments, `PAYMENT_NOTIFICATION.result` also includes `x402Info` with `x402Request`, `paymentSignatureHeader`, and `x402Response`.

#### SUBSCRIPTION_STATUS_NOTIFICATION / SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION

These two notification types share the same payload structure:

```json
{
  "eventType": "SUBSCRIPTION_STATUS_NOTIFICATION",
  "result": {
    "subscriptionId": "SC2026xxxxxxxxxxxxxxxxxxxxxxxxxx",
    "subscriptionRequest": "sub_req_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
    "merchantSubscriptionId": "sub_req_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
    "subscriptionStatus": "ACTIVE",
    "currency": "USD",
    "userCurrency": "USD",
    "amount": "109.00",
    "requestedAt": "2026-02-28T10:05:58.000Z",
    "updatedAt": "2026-02-28T10:06:10.000Z",
    "userInfo": {
      "userId": "user@example.com",
      "userEmail": "user@example.com"
    },
    "merchantInfo": {
      "merchantId": "YOUR_MERCHANT_ID"
    },
    "goodsInfo": {
      "goodsId": "goods_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "goodsName": "Sample Product"
    },
    "productInfo": {
      "periodType": "MONTHLY",
      "periodInterval": "1",
      "currentPeriod": "1",
      "startDateTime": "2026-02-28T10:06:10.000Z",
      "nextPaymentDateTime": "2026-03-28T10:06:10.000Z",
      "description": "Sample Product"
    },
    "paymentInfo": {
      "productName": "SUBSCRIPTION",
      "payMethodType": "CREDITCARD",
      "payMethodName": "CC_VISA",
      "payMethodProperties": "{}"
    },
    "paymentDetails": [
      {
        "period": "1",
        "acquiringOrderId": "A2026xxxxxxxxxxxxxxxxxxxx",
        "orderAmount": "109.00",
        "orderCurrency": "USD",
        "orderStatus": "PAY_SUCCESS",
        "orderUpdatedAt": "2026-02-28T10:06:10.000Z"
      }
    ]
  }
}
```
<!-- sdk-sync:end:Webhook%20Notification%20Payload%20Examples -->

<!-- sdk-sync:start:Payment%20Method%20Types -->
## Payment Method Types

### payMethodType Reference

| Type | Description | Example payMethodName |
|------|-------------|----------------------|
| `CREDITCARD` | Credit Card | CC_VISA, CC_MASTERCARD, CC_AMEX, CC_JCB, etc. |
| `DEBITCARD` | Debit Card | DC_VISA, DC_MASTERCARD, DC_ELO, etc. |
| `EWALLET` | E-Wallet | GCASH, DANA, PROMPTPAY, GRABPAY, etc. |
| `VA` | Virtual Account | BCA, BNI, BRI, MANDIRI, etc. |
| `APPLEPAY` | Apple Pay | APPLEPAY |
| `GOOGLEPAY` | Google Pay | GOOGLEPAY |

### Usage Examples

Specify a type and let the user choose on the checkout page:

```json
{"paymentInfo": {"payMethodType": "CREDITCARD"}}
```

Specify an exact payment method:

```json
{"paymentInfo": {"payMethodType": "CREDITCARD", "payMethodName": "CC_VISA"}}
```

Combine multiple types:

```json
{"paymentInfo": {"payMethodType": "CREDITCARD,DEBITCARD"}}
```

Select an e-wallet channel:

```json
{"paymentInfo": {"payMethodType": "EWALLET", "payMethodName": "GCASH"}}
```

> **Note**: For available `ProductName`, `PayMethodType`, `PayMethodName` values, merchants can log in to [Waffo Portal](https://dashboard.waffo.com) to view contracted payment methods (Home → Service → Pay-in).
<!-- sdk-sync:end:Payment%20Method%20Types -->

## Advanced Configuration

### Custom HTTP Transport

```go
import (
    "context"

    "github.com/waffo-com/waffo-go/v2"
    "github.com/waffo-com/waffo-go/v2/config"
    "github.com/waffo-com/waffo-go/v2/net"
)

type CustomTransport struct {
    // Your HTTP client
}

func (t *CustomTransport) Send(ctx context.Context, req *net.HttpRequest) (*net.HttpResponse, error) {
    // Custom implementation
    return nil, nil
}

func newClientWithCustomTransport() (*waffo.Waffo, error) {
    cfg, err := config.NewConfigBuilder().
        APIKey("your-api-key").
        PrivateKey("your-base64-encoded-private-key").
        WaffoPublicKey("waffo-public-key").
        CustomTransport(&CustomTransport{}).
        Build()
    if err != nil {
        return nil, err
    }
    return waffo.New(cfg), nil
}
```

### TLS Security Configuration

The SDK enforces TLS 1.2+ by default. No additional configuration is required.

```go
// TLS 1.2+ is enforced automatically in DefaultHttpTransport
transport := net.NewDefaultHttpTransport()
```

<!-- sdk-sync:start:Open%20Business%20Values%20and%20Custom%20Events -->
## Open Business Values and Custom Events

Business fields accept arbitrary strings and preserve their original value, including new statuses, currencies, products, periods and actions. The known constants are convenience values. A parsed response or a successful API code does not establish payment success; compare the relevant business status explicitly.

### Read protocol values without changing existing calls

These offline examples show the real SDK model/accessor APIs. `FUTURE_STATUS` is synthetic and does not declare server support. Parsing or API code success does not establish business success.

```go
package main

import (
    "encoding/json"
    "fmt"
    "github.com/waffo-com/waffo-go/v2/types/subscription"
)

func main() {
    var detail subscription.PaymentDetail
    if err := json.Unmarshal([]byte(`{"orderStatus":"INIT"}`), &detail); err != nil {
        panic(err)
    }
    fmt.Println(detail.OrderStatus)
}
```

`WebhookEventType` and concrete built-in notification types remain the known event catalogue. Unknown events return a signed failure unless your application registers that exact name. Register before serving callbacks; custom registrations are per instance, case-sensitive, and a later registration replaces the same name. The original five events require their dedicated methods. Pricing updates and cancellation schedules also accept exact-name registration. Blank names and invalid callbacks/configuration fail at registration with `S0006`; PHP rejects non-callable arguments with its native `TypeError`.

Java, Python and PHP custom callbacks must complete synchronously; PHP Promise/generator callbacks are unsupported. Python rejects async functions at registration and returns failure for an unexpected awaitable result. Node.js explicitly supports Promise callbacks.

The examples below take the **raw, unmodified UTF-8 body file** as their first argument and `WAFFO_WEBHOOK_SIGNATURE` as the request signature. Set `WAFFO_API_KEY`, `WAFFO_PRIVATE_KEY`, `WAFFO_PUBLIC_KEY` and Java/Python's `WAFFO_MERCHANT_ID` using your authorized configuration. They print the signed response header/body; in your HTTP adapter send those bytes with HTTP 200 and the `X-SIGNATURE` header. `EXAMPLE_CUSTOM_NOTIFICATION` is an offline example name: replace it and implement your business action against the event's real contract. Reject/throw/return an error if processing fails; Node.js awaits the callback, and Go converts callback errors or panics into failure responses.

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "os"

    "github.com/waffo-com/waffo-go/v2/config"
    "github.com/waffo-com/waffo-go/v2/core"
)

func main() {
    cfg, err := config.NewConfigBuilder().
        APIKey(os.Getenv("WAFFO_API_KEY")).
        PrivateKey(os.Getenv("WAFFO_PRIVATE_KEY")).
        WaffoPublicKey(os.Getenv("WAFFO_PUBLIC_KEY")).
        Environment(config.Sandbox).Build()
    if err != nil { log.Fatal(err) }
    handler, err := core.NewWebhookHandler(cfg).OnEvent("EXAMPLE_CUSTOM_NOTIFICATION", func(raw json.RawMessage) error {
        var notification map[string]interface{}
        if err := json.Unmarshal(raw, &notification); err != nil { return err }
        // Validate the event's documented fields and perform your business action here.
        fmt.Fprintln(os.Stderr, "Handled custom event:", notification["eventType"])
        return nil
    })
    if err != nil { log.Fatal(err) }
    body, err := os.ReadFile(os.Args[1])
    if err != nil { log.Fatal(err) }
    result := handler.HandleWebhook(string(body), os.Getenv("WAFFO_WEBHOOK_SIGNATURE"))
    if !result.Success { fmt.Fprintln(os.Stderr, result.Error) }
    fmt.Println("X-SIGNATURE: " + result.ResponseSignature)
    fmt.Println(result.ResponseBody)
}
```
<!-- sdk-sync:end:Open%20Business%20Values%20and%20Custom%20Events -->

## Handling New API Fields (ExtraParams)

When Waffo API adds new fields that are not yet defined in the SDK, you can use the ExtraParams feature to access these fields without waiting for an SDK update.

### Reading Unknown Fields from Responses

```go
// Unknown response fields are not exposed until the typed Go response DTO is updated.
// Upgrade waffo-go when the response field becomes officially supported.
```

### Sending Extra Fields in Requests

```go
// In Go, use the ExtraParams field (types.ExtraParams = map[string]interface{})
resp, err := client.Order().Create(ctx, &order.CreateOrderParams{
    PaymentRequestID: "REQ001",
    MerchantOrderID:  "ORDER001",
    // ... other required fields
    ExtraParams: types.ExtraParams{
        "newField": "value",                      // Extra field
        "nested":   map[string]interface{}{"key": 123}, // Nested object
    },
}, nil)
```

### Important Notes

> **Upgrade SDK Promptly**
>
> ExtraParams is designed as a **temporary solution** for accessing new API fields before SDK updates.
>
> **Best Practices:**
> 1. Check SDK release notes regularly for new field support
> 2. Once SDK officially supports the field, migrate from `getExtraParam("field")` to the official getter (e.g., `getField()`)
> 3. The SDK logs a warning when you use `getExtraParam()` on officially supported fields
>
> **Why migrate?**
> - Official getters provide type safety
> - Better IDE auto-completion and documentation
> - Reduced risk of typos in field names

## Error Handling

### Error Types

| Error Type | Error Code | Description |
|------------|------------|-------------|
| `WaffoError` | `S0002` | Invalid public key |
| `WaffoError` | `S0003` | Failed to sign request data |
| `WaffoError` | `S0004` | Response signature verification failed |
| `WaffoError` | `S0005` | Request serialization failed |
| `WaffoError` | `S0006` | Unexpected SDK error |
| `WaffoError` | `S0007` | Invalid private key |
| `WaffoUnknownStatusError` | `S0001` | Network error, unknown status |
| `WaffoUnknownStatusError` | `E0001` | Server returned unknown status |

> Business errors such as `A0003` are returned unchanged in `ApiResponse`; they are not converted to `S0004`. `S0004` only indicates that SDK verification of the response `X-SIGNATURE` failed.

### Error Handling Example

```go
import (
    waffoErrors "github.com/waffo-com/waffo-go/v2/errors"
)

resp, err := client.Order().Create(ctx, params, nil)
if err != nil {
    if waffoErr, ok := err.(*waffoErrors.WaffoError); ok {
        fmt.Printf("Waffo Error [%s]: %s\n", waffoErr.ErrorCode, waffoErr.Message)
    }
    if unknownErr, ok := err.(*waffoErrors.WaffoUnknownStatusError); ok {
        // Idempotent retry may be needed
        fmt.Printf("Unknown Status [%s]: %s\n", unknownErr.ErrorCode, unknownErr.Message)
    }
    return
}

if !resp.IsSuccess() {
    fmt.Printf("API Error: %s - %s\n", resp.GetCode(), resp.GetMessage())
}
```

## Testing

### Unit Tests

Run unit tests with:

```bash
cd packages/waffo-go
go test ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

### E2E Tests

E2E tests verify the SDK's integration with the real Waffo API using browser automation.

#### Prerequisites

1. Install Playwright browsers:
```bash
go run github.com/playwright-community/playwright-go/cmd/playwright install
```

2. Configure test credentials:
```bash
# Copy the example config
cp test/e2e/application-test.yml.example test/e2e/application-test.yml

# Edit with your sandbox credentials
vim test/e2e/application-test.yml
```

#### Running E2E Tests

```bash
# Run E2E tests (headless mode)
go test -tags=e2e ./test/e2e/... -v

# Run with visible browser (for debugging)
E2E_HEADLESS=false go test -tags=e2e ./test/e2e/... -v

# Run with screenshots
E2E_SCREENSHOT=true go test -tags=e2e ./test/e2e/... -v

# Run specific test
go test -tags=e2e ./test/e2e/... -run TestPaymentFlow -v
```

#### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `E2E_HEADLESS` | `true` | Run browser in headless mode |
| `E2E_SCREENSHOT` | `false` | Save screenshots during tests |
| `E2E_SCREENSHOT_PATH` | `test-screenshots` | Screenshot save directory |
| `E2E_TIMEOUT` | `30000` | Default timeout in milliseconds |
| `E2E_BROWSER` | `firefox` | Browser type (firefox/chromium/webkit) |
| `WAFFO_E2E_CONFIG` | - | Path to config file |

#### Test Card

Use the following test card in sandbox environment:

| Field | Value |
|-------|-------|
| Card Number | 4111 1111 1111 1111 |
| Expiry | 09/28 |
| CVV | 123 |
| Holder | Tom Clause |

<!-- sdk-sync:start:Error%20Code%20Classification -->
### Error Code Classification

Error codes are classified by first letter:

| Prefix | Category | Description |
|--------|----------|-------------|
| **S** | SDK Internal Error | SDK client internal error such as network timeout, signing failure, etc. |
| **A** | Merchant Related | Parameter, signature, permission, contract issues on merchant side |
| **B** | User Related | User status, balance, authorization issues |
| **C** | System Related | Waffo system or payment channel issues |
| **D** | Risk Related | Risk control rejection |
| **E** | Unknown Status | Server returned unknown status |
<!-- sdk-sync:end:Error%20Code%20Classification -->

<!-- sdk-sync:start:Complete%20Error%20Code%20Table -->
### Complete Error Code Table

#### SDK Internal Errors (Sxxxx)

| Code | Description | Exception Type | Handling Suggestion |
|------|-------------|----------------|---------------------|
| `S0001` | Network Error | `WaffoUnknownStatusError` | **Status unknown**, need to query order to confirm |
| `S0002` | Invalid Public Key | `WaffoError` | Check if public key is valid Base64 encoded X509 format |
| `S0003` | RSA Signing Failed | `WaffoError` | Check if private key format is correct |
| `S0004` | Response Signature Verification Failed | `ApiResponse.error()` | Check Waffo public key config, contact Waffo |
| `S0005` | Request Serialization Failed | `ApiResponse.error()` | Check request parameter format |
| `S0006` | SDK Unknown Error | `ApiResponse.error()` | Check logs, contact technical support |
| `S0007` | Invalid Private Key | `WaffoError` | Check if private key is valid Base64 encoded PKCS8 format |

> **Important**: `S0001` and `E0001` (returned by server) indicate **unknown status**. Do not close order directly! Should call query API or wait for webhook to confirm actual status.

#### Merchant Related Errors (Axxxxx)

| Code | Description | HTTP Status |
|------|-------------|-------------|
| `0` | Success | 200 |
| `A0001` | Invalid API Key | 401 |
| `A0002` | Invalid Signature | 401 |
| `A0003` | Parameter Validation Failed | 400 |
| `A0004` | Insufficient Permission | 401 |
| `A0005` | Merchant Limit Exceeded | 400 |
| `A0006` | Merchant Status Abnormal | 400 |
| `A0007` | Unsupported Transaction Currency | 400 |
| `A0008` | Transaction Amount Exceeded | 400 |
| `A0009` | Order Not Found | 400 |
| `A0010` | Merchant Contract Does Not Allow This Operation | 400 |
| `A0011` | Idempotent Parameter Mismatch | 400 |
| `A0012` | Merchant Account Insufficient Balance | 400 |
| `A0013` | Order Already Paid, Cannot Cancel | 400 |
| `A0014` | Refund Rules Do Not Allow Refund | 400 |
| `A0015` | Payment Channel Does Not Support Cancel | 400 |
| `A0016` | Payment Channel Rejected Cancel | 400 |
| `A0017` | Payment Channel Does Not Support Refund | 400 |
| `A0018` | Payment Method Does Not Match Merchant Contract | 400 |
| `A0019` | Cannot Refund Due to Chargeback Dispute | 400 |
| `A0020` | Payment Amount Exceeds Single Transaction Limit | 400 |
| `A0021` | Cumulative Payment Amount Exceeds Daily Limit | 400 |
| `A0022` | Multiple Products Exist, Need to Specify Product Name | 400 |
| `A0023` | Token Expired, Cannot Create Order | 400 |
| `A0024` | Exchange Rate Expired, Cannot Process Order | 400 |
| `A0025` | Period number must be greater than one | 400 |
| `A0026` | Unsupported Checkout Language | 400 |
| `A0027` | Refund Count Reached Limit (50 times) | 400 |
| `A0028` | The subscription is still in progress or has failed, so the management URL is unavailable | 400 |
| `A0029` | Invalid Card Data Provided by Merchant | 400 |
| `A0030` | Card BIN Not Found | 400 |
| `A0031` | Unsupported Card Scheme or Card Type | 400 |
| `A0032` | Invalid Payment Token Data | 400 |
| `A0033` | Multiple Payment Methods with Same Name, Need to Specify Country | 400 |
| `A0034` | Order Expiry Time Provided by Merchant Has Passed | 400 |
| `A0035` | Current Order Does Not Support Capture Operation | 400 |
| `A0036` | Current Order Status Does Not Allow Capture Operation | 400 |
| `A0037` | User Payment Token Invalid or Expired | 400 |
| `A0038` | MIT Transaction Requires Verified User Payment Token | 400 |
| `A0039` | Order Already Refunded by Chargeback Prevention Service | 400 |
| `A0040` | Order Cannot Be Created Concurrently | 400 |
| `A0041` | Chargeback does not exist | 400 |
| `A0042` | Chargeback status is already final | 400 |
| `A0043` | The current status does not allow evidence submission | 400 |
| `A0044` | File does not exist | 400 |
| `A0045` | MIT Transaction Cannot Process, tokenId Status Unverified | 400 |
| `A0046` | Access denied: the request IP is not in the whitelist | 401 |
| `A0047` | The checkout page language format is invalid. It must follow IETF BCP 47: a two-letter ISO 639-1 language code, an optional four-letter ISO 15924 script code, and an optional two-letter ISO 3166-1 alpha-2 region code | 400 |
| `A0048` | The previous plan change is still in payment. Wait for the payment process to finish before switching plans | 400 |
| `A0049` | The previous plan change is being cancelled. Retry later | 400 |
| `A0050` | The previous plan change has been paid successfully. Start a new change from the latest active plan | 400 |
| `A0051` | The declared tax amount does not match the tax calculated for this order | 400 |
| `A0052` | No available payment method supports the declared tax for this order | 400 |
| `A0053` | Missing billing information required to validate the declared tax amount | 400 |
| `A0054` | Another plan change request for this subscription is being processed. Retry later | 400 |
| `A0055` | The subscription is being modified. Retry later | 400 |
| `A0056` | `scheduledCancelAt` must be later than now and no later than the subscription end time | 400 |
| `A0058` | The subscription has a scheduled cancellation. Resume it before changing the plan or amount | 400 |
| `A0059` | The subscription has a scheduled cancellation. Resume it before cancelling immediately | 400 |
| `A0060` | The scheduled cancellation has reached its effective time and can no longer be rescheduled | 400 |
| `A0061` | Merchant is not allowed to initiate MIT | 400 |
| `A0062` | This subscription does not support scheduled cancellation | 400 |
| `A0063` | Payment session is invalid or has expired, please create a new session. | 400 |
| `A0064` | This payment request id already has an order, use a new one to create a session. | 400 |
| `A0065` | The confirm token is no longer valid, please reload the payment session and try again. | 400 |
| `A0066` | This payment session has already been submitted, please create a new session. | 400 |
| `A0067` | Some required fields are missing, please complete them and try again. | 400 |
| `A0068` | Card data and wallet payment token must not be sent when creating a payment session. The Element SDK submits them at confirm. | 400 |
| `A0069` | Pre-payment validation is not supported for this pay method. | 400 |
| `A0070` | The price of this payment session has changed, please refresh the session and try again. | 400 |
| `A0071` | The agent payment credential is invalid or does not match the order. Do not retry with the same credential. | 400 |
| `A0072` | The agent payment credential has expired. Request a new payment challenge and retry. | 400 |
| `A0073` | The previous repayment for this period is still in payment. Wait for the payment process to end before starting a new one. | 400 |
| `A0074` | The previous repayment for this period is being cancelled. Retry later. | 400 |
| `A0075` | The previous repayment for this period has been paid successfully. This period no longer needs to be repaid. | 400 |
| `A0076` | The previous seat add-on has been paid successfully, please initiate a new one based on the latest subscription amount. | 400 |
| `A0077` | The previous seat add-on is still in payment, please wait for the payment process to end before initiating a new one. | 400 |
| `A0078` | The previous seat add-on is being cancelled, please retry later. | 400 |
| `A0079` | This payment session has no card pay method, so a card tokenization session is not available. | 400 |
| `A0080` | No payment channel supports MIT for this payment method | 400 |
| `A0081` | Customer dispute does not exist | 400 |
| `A0082` | The merchant is not allowed to close customer disputes | 400 |
| `A0083` | Current status does not allow closing the dispute | 400 |
| `A0085` | Promotion resource does not exist | 400 |
| `A0086` | The current status of the promotion resource does not allow this operation | 400 |
| `A0087` | The promotion code already exists | 400 |
| `A0088` | The request was rejected by the promotion configuration or limit | 400 |
| `A0089` | The subscription has a payment in progress and cannot be cancelled for now, please retry later. | 400 |
| `A0090` | The subscription cancellation is in progress, please retry later. | 400 |
| `A0091` | Too many attachments | 400 |
| `A0092` | An attachment exceeds the size limit | 400 |
| `A0093` | Attachments exceed the total size limit | 400 |
| `A0094` | Attachment format is not supported | 400 |
| `A0095` | The customer dispute is being processed, please retry later. | 400 |
| `A0096` | This chargeback is reviewed by the clearing institution, no merchant action is required. You will be notified of the result. | 400 |
| `A0097` | This operation is not allowed within 72 hours before the next billing date. Please wait until the upcoming payment is completed. | 400 |
| `A0098` | This action is no longer available. | 400 |
| `A0099` | The subscription is pending user authorization. Scheduled cancellation and Resume is available after the authorization is completed | 400 |

#### User Related Errors (Bxxxxx)

| Code | Description | HTTP Status |
|------|-------------|-------------|
| `B0001` | User Status Abnormal | 400 |
| `B0002` | User Limit Exceeded | 400 |
| `B0003` | User Insufficient Balance | 400 |
| `B0004` | User Did Not Pay Within Timeout | 400 |
| `B0005` | User Authorization Failed | 400 |
| `B0006` | Invalid Phone Number | 400 |
| `B0007` | Invalid Email Format | 400 |
| `B0008` | Auth code is invalid | 400 |
| `B0009` | Auth code has expired | 400 |
| `B0010` | Auth code has been used | 400 |
| `B0011` | Access token is invalid | 400 |
| `B0012` | Access token has expired | 400 |
| `B0013` | Access token does not exist | 400 |
| `B0014` | The card is not activated | 400 |
| `B0015` | The card has been closed | 400 |
| `B0016` | The card number is invalid | 400 |

#### System Related Errors (Cxxxxx)

| Code | Description | HTTP Status |
|------|-------------|-------------|
| `C0001` | System Error | 500 |
| `C0002` | Merchant Contract Invalid | 500 |
| `C0003` | Order Status Invalid, Cannot Continue Processing | 500 |
| `C0004` | Order Information Mismatch | 500 |
| `C0005` | Payment Channel Rejected | 503 |
| `C0006` | Payment Channel Error | 503 |
| `C0007` | Payment Channel Under Maintenance | 503 |

#### Risk Related Errors (Dxxxxx)

| Code | Description | HTTP Status |
|------|-------------|-------------|
| `D0001` | Risk Control Rejected | 406 |
| `D0002` | Risk transaction limit | 406 |

#### Unknown Status Errors (Exxxxx)

| Code | Description | HTTP Status |
|------|-------------|-------------|
| `E0001` | Unknown Status (Need to query or wait for callback) | 500 |

> **Note**: When receiving `E0001` error code, it indicates transaction status is unknown. **Do not close order directly**, should call query API to confirm actual status, or wait for webhook callback notification.
<!-- sdk-sync:end:Complete%20Error%20Code%20Table -->

<!-- sdk-sync:start:Environment%20URLs -->
### Environment URLs

| Environment | Base URL | Description |
|-------------|----------|-------------|
| `SANDBOX` | `https://api-sandbox.waffo.com` | Test environment |
| `PRODUCTION` | `https://api.waffo.com` | Production environment |
<!-- sdk-sync:end:Environment%20URLs -->

<!-- sdk-sync:start:Timeout%20Configuration%20Recommendations -->
### Timeout Configuration Recommendations

| Operation Type | Connect Timeout | Read Timeout | Notes |
|----------------|-----------------|--------------|-------|
| Create Order | 5s | 30s | Recommended |
| Create Subscription | 5s | 30s | Recommended |
| Refund Operation | 5s | 30s | Recommended |
| Query Operations | 5s | 15s | Can be shorter |
<!-- sdk-sync:end:Timeout%20Configuration%20Recommendations -->

<!-- sdk-sync:start:Connection%20Pool%20Recommendations -->
### Connection Pool Recommendations

| Scenario | Max Connections | Max Per Route | Notes |
|----------|-----------------|---------------|-------|
| Low Traffic (< 10 QPS) | 20 | 10 | Default config sufficient |
| Medium Traffic (10-100 QPS) | 50 | 20 | Consider using OkHttp |
| High Traffic (> 100 QPS) | 100-200 | 50 | Consider Apache HttpClient |
<!-- sdk-sync:end:Connection%20Pool%20Recommendations -->

<!-- sdk-sync:start:Update%20Subscription -->
#### Update Subscription

Update the billing amounts of an active subscription without re-authorization. Provide `subscriptionRequest` or `subscriptionId`. To charge a seat add-on immediately, include `topupInfo`; the updated billing amounts take effect from the next billing period.

```go
resp, err := client.Subscription().Update(ctx, &subscription.UpdateSubscriptionParams{
    SubscriptionID: "subscription_id",
    Amount:         "129.00", // New per-period amount from the next billing period
    ProductInfo: &subscription.UpdateProductInfo{
        TrialPeriodAmount: "0",
        ScheduledAmounts: []subscription.ScheduledAmount{
            {Period: "2", Amount: "99.00"}, // Per-period override
            {Period: "3", Amount: "129.00"},
        },
    },
    TopupInfo: &subscription.SubscriptionUpdateTopupInfo{
        TopupRequest:   "mimo-topup-001", // Idempotency key for this top-up
        TopupAmount:    "30.00",           // Amount charged immediately
        Description:    "Seat add-on 3 seats",
        OrderExpiredAt: "2030-01-01T00:00:00Z",
    },
}, nil)
if err != nil {
    log.Fatal(err)
}
if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("Previous Amount: %s\n", data.PreviousAmount)
    fmt.Printf("New Amount: %s\n", data.NewAmount)
    fmt.Printf("Next Effective Period: %s\n", data.NextEffectivePeriod)
    fmt.Printf("Top-up Order: %s\n", data.TopupInfo.AcquiringOrderID)
    fmt.Printf("Top-up Status: %s\n", data.TopupInfo.TopupStatus)
}
```
<!-- sdk-sync:end:Update%20Subscription -->

<!-- sdk-sync:start:Payment%20and%20Subscription%20API%20Fields -->
### Payment and Subscription API Fields

The SDK exposes these fields through the existing methods. Response fields are returned when applicable to the order or subscription.

| Method | Fields |
|---|---|
| Order create and inquiry | `paymentInfo.receiptTemplateId`, `paymentInfo.restrictAccessToken`, `paymentInfo.setupFutureUsage`, and `mppInfo`. Inquiry also returns `subscriptionInfo` with `merchantRequest` and `subscriptionEvent`. |
| Refund inquiry | `merchantId`. |
| Subscription create | `paymentTokenData`, `userInfo.userBrowserIp`, `userInfo.userAgent`, `paymentInfo.userPaymentAccessToken`, `paymentInfo.receiptTemplateId`, and `paymentInfo.payMethodCountry`. |
| Subscription inquiry, change, and change inquiry | `paymentInfo.payMethodCountry`. A change request can also carry `paymentInfo.cashierLanguage`. Inquiry returns `scheduledCancelAt` and, with `paymentDetails: 1`, can include `topupDetails` and `repaymentDetails` for each period. |
| Subscription cancel | `scheduledCancelAt` in the request and response. |
| Pay method config inquiry | `payMethodDetails[].userCurrency`. |

The example uses an initialized client and a subscription payment's acquiring order ID. Examples of `subscriptionEvent` include `PERIOD_CHARGE` and `USER_ADD_PAYMENT_METHOD`. A top-up payment notification uses `TOPUP_CHARGE`. Adding a payment method may omit `period`.

```go
result, err := client.Order().Inquiry(ctx, &order.InquiryOrderParams{
    AcquiringOrderID: "acquiring_order_id",
}, nil)
if err != nil {
    log.Fatal(err)
}
if !result.IsSuccess() {
    log.Fatal(result.GetCode())
}
if data := result.GetData(); data != nil && data.SubscriptionInfo != nil {
    fmt.Println(data.SubscriptionInfo.MerchantRequest, data.SubscriptionInfo.SubscriptionEvent)
}
```
<!-- sdk-sync:end:Payment%20and%20Subscription%20API%20Fields -->

<!-- sdk-sync:start:Revoke%20a%20Scheduled%20Cancellation -->
#### Revoke a Scheduled Cancellation

Call `resume` before a scheduled cancellation takes effect. The client can supply `merchantId` from configuration. An active subscription returns `ACTIVE` even if it had no pending cancellation. Query the subscription to confirm `scheduledCancelAt` is cleared. This call cannot reactivate a cancelled subscription.

```go
resp, err := client.Subscription().Resume(ctx, &subscription.ResumeSubscriptionParams{
    SubscriptionID: "subscription_id",
}, nil)
if err != nil {
    log.Fatal(err)
}
```
<!-- sdk-sync:end:Revoke%20a%20Scheduled%20Cancellation -->

## Support

- 📧 Email: sdk-support@waffo.com
- 📚 Documentation: [https://docs.waffo.com](https://docs.waffo.com)
- 🐛 Issues: [GitHub Issues](https://github.com/waffo-com/waffo-sdk/issues)

## License

[MIT License](LICENSE)
