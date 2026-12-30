# Waffo Go SDK

<!-- Synced with waffo-sdk/README_CN.md @ commit 990c7d1 -->

[English](README.md) | **中文**

[![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[Waffo 支付平台](https://www.waffo.com) 官方 Go SDK，为 AI 产品、SaaS 服务等提供一站式全球支付解决方案。

## 简介

### 核心功能

- **全球支付**：支持信用卡、借记卡、电子钱包、虚拟账户等多种支付方式，覆盖全球主流支付渠道
- **订阅管理**：完整的订阅生命周期管理，支持试用期、周期性扣款、订阅升降级
- **退款处理**：灵活的全额/部分退款能力，支持退款状态追踪
- **Webhook 通知**：支付结果、退款、订阅状态变更等实时推送通知
- **安全可靠**：PCI DSS 认证，RSA 签名验证，强制 TLS 1.2+ 加密传输

### 适用场景

| 场景 | 描述 |
|------|------|
| **AI 产品** | ChatGPT 类应用、AI 写作工具、AI 绘画，按量计费或订阅制 |
| **SaaS 服务** | 企业软件订阅、在线协作工具、云服务，周期性支付 |
| **内容平台** | 会员订阅、付费内容、打赏场景 |

## 目录

- [环境要求](#环境要求)
- [安装](#安装)
- [快速开始](#快速开始)
- [配置](#配置)
  - [框架集成](#框架集成)
- [API 使用](#api-使用)
  - [订单管理](#订单管理)
  - [订阅管理](#订阅管理)
  - [退款查询](#退款查询)
  - [商户配置](#商户配置)
- [高级配置](#高级配置)
  - [自定义 HTTP 传输层](#自定义-http-传输层)
  - [TLS 安全配置](#tls-安全配置)
- [Webhook 处理](#webhook-处理)
- [支付方式类型](#支付方式类型)
- [处理新增 API 字段 (ExtraParams)](#处理新增-api-字段-extraparams)
- [错误处理](#错误处理)
- [支持](#支持)
- [许可证](#许可证)
- [配置 DNS 缓存 TTL](#配置-dns-缓存-ttl)
- [开放业务取值与自定义事件](#开放业务取值与自定义事件)

## 环境要求

- Go 1.20+
- 无外部依赖（仅使用标准库）

### 版本兼容性

| Go 版本 | 支持状态 |
|---------|----------|
| 1.22.x | ✅ 完全支持 |
| 1.21.x | ✅ 完全支持（推荐） |
| 1.20.x | ✅ 完全支持 |
| < 1.20 | ❌ 不支持 |

## 安装

```bash
go get github.com/waffo-com/waffo-go/v2
```

## 快速开始

### 1. 初始化 SDK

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
        WaffoPublicKey("waffo-public-key").           // 从 Waffo 控制台获取
        MerchantID("your-merchant-id").               // 自动注入到请求中
        Environment(config.Sandbox).                   // Sandbox 或 Production
        Build()
    if err != nil {
        log.Fatal(err)
    }

    client := waffo.New(cfg)
    _ = client // 使用 client 调用下文展示的 API
}
```

### 2. 创建支付订单

```go
import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/waffo-com/waffo-go/v2/types/order"
)

ctx := context.Background()

// 生成幂等键（最长 32 位）
paymentRequestID := fmt.Sprintf("%032x", time.Now().UnixNano())
// 重要：将此 ID 持久化到数据库，用于重试和查询

resp, err := client.Order().Create(ctx, &order.CreateOrderParams{
    PaymentRequestID: paymentRequestID,
    MerchantOrderID:  fmt.Sprintf("ORDER_%d", time.Now().UnixMilli()),
    OrderCurrency:    "HKD",
    OrderAmount:      "100.00",
    OrderDescription: "测试商品",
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
    fmt.Printf("跳转地址: %s\n", data.FetchRedirectURL())
    fmt.Printf("收单订单 ID: %s\n", data.AcquiringOrderID)
} else {
    fmt.Printf("错误: %s - %s\n", resp.GetCode(), resp.GetMessage())
}
```

### 3. 处理 Webhook 通知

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
                fmt.Printf("支付 %s: %s\n", n.Result.AcquiringOrderID, n.Result.OrderStatus)
            }
        }).
        OnRefund(func(n *core.RefundNotification) {
            if n.Result != nil {
                fmt.Printf("退款 %s: %s\n", n.Result.RefundRequestID, n.Result.RefundStatus)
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

## 配置

### 配置选项

| 选项 | 类型 | 必填 | 默认值 | 描述 |
|------|------|------|--------|------|
| `APIKey` | `string` | ✅ | - | 从 Waffo 控制台获取的 API Key |
| `PrivateKey` | `string` | ✅ | - | Base64 编码的 PKCS#8 私钥 |
| `WaffoPublicKey` | `string` | ✅ | - | Base64 编码的 X.509 公钥（Waffo 提供） |
| `MerchantID` | `string` | ❌ | - | 商户 ID，用于自动注入 |
| `Environment` | `Environment` | ❌ | `Sandbox` | `Sandbox` 或 `Production` |
| `ConnectTimeout` | `int64` | ❌ | `10000` | 连接超时（毫秒） |
| `ReadTimeout` | `int64` | ❌ | `30000` | 读取超时（毫秒） |

### 环境变量

```go
// 从环境变量初始化
client, err := waffo.FromEnv()
```

| 变量 | 描述 |
|------|------|
| `WAFFO_API_KEY` | API Key（必填） |
| `WAFFO_PRIVATE_KEY` | Base64 编码的私钥（必填） |
| `WAFFO_PUBLIC_KEY` | Base64 编码的 Waffo 公钥（必填） |
| `WAFFO_ENVIRONMENT` | `SANDBOX` 或 `PRODUCTION`（默认：SANDBOX） |
| `WAFFO_MERCHANT_ID` | 商户 ID（可选） |

### 框架集成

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
            // 处理支付通知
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
            // 处理支付通知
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
            // 处理支付通知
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

## API 使用

### 订单管理

#### 创建订单

```go
resp, err := client.Order().Create(ctx, &order.CreateOrderParams{
    MerchantOrderID:  "ORDER-123",
    PaymentRequestID: "REQ-123",
    OrderAmount:      "99.99",
    OrderCurrency:    "USD",
    OrderDescription: "高级套餐",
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

<!-- sdk-sync:start:%E6%8C%89%E9%A1%BA%E5%BA%8F%E4%BC%A0%E5%85%A5%E5%A4%9A%E4%B8%AA%E6%94%AF%E4%BB%98%20Token -->
#### 按顺序传入多个支付 Token

在创建一次性支付订单时，按场景选一个对象传入 `paymentInfo`。`userPaymentAccessToken` 可按优先顺序传 1–4 个逗号分隔的 Token，总长最多 512 个字符。

- 用户发起支付（CIT）时，默认只能使用传入的卡。示例 `cit` 显式设置 `restrictAccessToken` 为 `false`，收银台先展示传入的卡，也允许其他支付方式。
- 商户发起扣款（MIT）时，示例 `mit` 使用非定期扣款。服务端按序尝试，忽略上述开关。商户只需发起一次创建请求。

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
<!-- sdk-sync:end:%E6%8C%89%E9%A1%BA%E5%BA%8F%E4%BC%A0%E5%85%A5%E5%A4%9A%E4%B8%AA%E6%94%AF%E4%BB%98%20Token -->

#### 查询订单

```go
resp, err := client.Order().Inquiry(ctx, &order.InquiryOrderParams{
    PaymentRequestID: "REQ-123",
}, nil)

if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("订单状态: %s\n", data.OrderStatus)
}
```

#### 取消订单

```go
resp, err := client.Order().Cancel(ctx, &order.CancelOrderParams{
    PaymentRequestID: "REQ-123",
}, nil)
```

### 订阅管理

#### 创建订阅

```go
resp, err := client.Subscription().Create(ctx, &subscription.CreateSubscriptionParams{
    SubscriptionRequest:    "SUB-REQ-123",
    MerchantSubscriptionID: "MERCHANT-SUB-123",
    Amount:                 "9.99",
    Currency:               "USD",
    ProductInfo: &subscription.ProductInfo{
        Description:    "高级套餐",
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

#### 查询订阅

```go
resp, err := client.Subscription().Inquiry(ctx, &subscription.InquirySubscriptionParams{
    SubscriptionRequest: "SUB-REQ-123",
}, nil)
```

#### 取消订阅

```go
resp, err := client.Subscription().Cancel(ctx, &subscription.CancelSubscriptionParams{
    SubscriptionID: "SUB-123",
}, nil)
```

<!-- sdk-sync:start:%E8%AE%A2%E9%98%85%E5%8F%98%E6%9B%B4%E7%A4%BA%E4%BE%8B -->
#### 订阅变更示例

变更现有订阅到新的计划（升级或降级）。

```go
import (
    "errors"

    waffoErrors "github.com/waffo-com/waffo-go/v2/errors"
)

// 新订阅请求 ID
subscriptionRequest := fmt.Sprintf("%032x", time.Now().UnixNano())
originSubscriptionRequest := "original-subscription-request-id"

resp, err := client.Subscription().Change(ctx, &subscription.ChangeSubscriptionParams{
    SubscriptionRequest:       subscriptionRequest,
    OriginSubscriptionRequest: originSubscriptionRequest,
    RemainingAmount:           "50.00", // 原订阅剩余价值
    Currency:                  "HKD",
    RequestedAt:               time.Now().UTC().Format(time.RFC3339),
    NotifyURL:                 "https://your-site.com/webhook/subscription",
    ProductInfoList: []subscription.SubscriptionChangeProductInfo{
        {
            Description:    "年度高级订阅（12个月）",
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
        GoodsName: "高级计划",
    },
    PaymentInfo: &subscription.SubscriptionPaymentInfo{
        ProductName: "SUBSCRIPTION",
    },
    MerchantInfo: &subscription.SubscriptionMerchantInfo{},
    // 可选字段
    MerchantSubscriptionID:    fmt.Sprintf("MSUB_UPGRADE_%d", time.Now().UnixMilli()),
    SuccessRedirectURL:        "https://your-site.com/subscription/upgrade/success",
    FailedRedirectURL:         "https://your-site.com/subscription/upgrade/failed",
    CancelRedirectURL:         "https://your-site.com/subscription/upgrade/cancel",
    SubscriptionManagementURL: "https://your-site.com/subscription/manage",
}, nil)

if err != nil {
    var unknownErr *waffoErrors.WaffoUnknownStatusError
    if errors.As(err, &unknownErr) {
        // 状态未知 - 不要假设失败！用户可能已完成支付
        log.Printf("状态未知，需要查询确认: %v", unknownErr)

        // 正确处理：调用查询 API 确认实际状态
        inquiryResp, _ := client.Subscription().ChangeInquiry(ctx, &subscription.ChangeInquiryParams{
            SubscriptionRequest: subscriptionRequest,
        }, nil)
        _ = inquiryResp
        // 或等待 Webhook 回调通知
    } else {
        log.Fatal(err)
    }
} else if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("变更状态: %s\n", data.SubscriptionChangeStatus)
    fmt.Printf("新订阅 ID: %s\n", data.SubscriptionID)

    if data.SubscriptionChangeStatus == "AUTHORIZATION_REQUIRED" {
        // 用户需要授权
        fmt.Printf("重定向用户到: %s\n", data.FetchRedirectURL())
    } else if data.SubscriptionChangeStatus == "SUCCESS" {
        // 变更成功完成
        fmt.Println("订阅升级成功")
    }
}
```

#### 查询订阅变更状态

```go
resp, err := client.Subscription().ChangeInquiry(ctx, &subscription.ChangeInquiryParams{
    SubscriptionRequest: "new-subscription-request-id",
}, nil)
if err != nil {
    log.Fatal(err)
}
if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("变更状态: %s\n", data.SubscriptionChangeStatus)
    fmt.Printf("新订阅 ID: %s\n", data.SubscriptionID)
}
```

#### 订阅变更状态值

| 状态 | 说明 |
|------|------|
| `IN_PROGRESS` | 变更处理中 |
| `AUTHORIZATION_REQUIRED` | 需要用户授权（重定向到 webUrl） |
| `SUCCESS` | 变更成功完成 |
| `CLOSED` | 变更已关闭（超时或失败） |
<!-- sdk-sync:end:%E8%AE%A2%E9%98%85%E5%8F%98%E6%9B%B4%E7%A4%BA%E4%BE%8B -->

### 退款查询

```go
resp, err := client.Refund().Inquiry(ctx, &refund.InquiryRefundParams{
    RefundRequestID: "REFUND-123",
}, nil)

if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("退款状态: %s\n", data.RefundStatus)
}
```

### 商户配置

```go
resp, err := client.MerchantConfig().Inquiry(ctx, &merchant.InquiryMerchantConfigParams{
    // 参数
}, nil)
```

<!-- sdk-sync:start:%E6%9F%A5%E8%AF%A2%E5%8F%AF%E7%94%A8%E6%94%AF%E4%BB%98%E6%96%B9%E5%BC%8F%E7%A4%BA%E4%BE%8B -->
#### 查询可用支付方式示例

`payMethodDetails` 响应会返回支付方式类别、支持币种、订单金额上下限和退款策略。实时可用性暂时不可获取时，`currentStatus` 可能为空。

```go
import "github.com/waffo-com/waffo-go/v2/types/merchant"

// 配置了 MerchantID 时会自动注入 merchantId
resp, err := client.PayMethodConfig().Inquiry(ctx, &merchant.InquiryPayMethodConfigParams{}, nil)
if err != nil {
    log.Fatal(err)
}
if resp.IsSuccess() {
    data := resp.GetData()
    for _, detail := range data.PayMethodDetails {
        refundAllowed := "未提供"
        if detail.RefundAllowed != nil {
            refundAllowed = fmt.Sprint(*detail.RefundAllowed)
        }
        fmt.Printf("支付方式: %s, 类别: %s, 国家: %s, 币种: %s, 最小金额: %s, 最大金额: %s, 退款策略: %s, 当前状态: %s\n",
            detail.PayMethodName, detail.PayMethodType, detail.Country, detail.Currency,
            detail.OrderAmountMin, detail.OrderAmountMax, refundAllowed, detail.CurrentStatus)
    }
} else {
    log.Printf("支付方式配置查询失败: %s - %s", resp.GetCode(), resp.GetMessage())
}
```
<!-- sdk-sync:end:%E6%9F%A5%E8%AF%A2%E5%8F%AF%E7%94%A8%E6%94%AF%E4%BB%98%E6%96%B9%E5%BC%8F%E7%A4%BA%E4%BE%8B -->

## 高级配置

### 自定义 HTTP 传输层

```go
import (
    "context"

    "github.com/waffo-com/waffo-go/v2"
    "github.com/waffo-com/waffo-go/v2/config"
    "github.com/waffo-com/waffo-go/v2/net"
)

type CustomTransport struct {
    // 你的 HTTP 客户端
}

func (t *CustomTransport) Send(ctx context.Context, req *net.HttpRequest) (*net.HttpResponse, error) {
    // 自定义实现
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

### TLS 安全配置

SDK 默认强制使用 TLS 1.2+，无需额外配置。

```go
// DefaultHttpTransport 自动强制使用 TLS 1.2+
transport := net.NewDefaultHttpTransport()
```

<!-- sdk-sync:start:%E9%92%B1%E5%8C%85%E5%9C%B0%E5%9D%80%E6%9F%A5%E8%AF%A2%E7%A4%BA%E4%BE%8B -->
#### 钱包地址查询示例 (x402)

通过 `paymentOptions` 查询 x402 支付的全部链上收款选项。每项包含网络、代币合约、收款地址及可选的代币精度 decimals。

```go
import "github.com/waffo-com/waffo-go/v2/types/wallet"

// PaymentRequestID: 唯一幂等键；OrderCurrency: 第一阶段支持 USDC
// MerchantInfo 在配置了 MerchantID 时会自动注入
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
    fmt.Printf("钱包地址查询失败: %s %s\n", resp.GetCode(), resp.GetMessage())
}
```

#### 钱包查询响应字段

| 字段 | 说明 |
|------|------|
| `paymentOptions` | 可选收款选项数组，可能为空、缺失或 null |
| `paymentOptions[].network` | 可选 CAIP-2 网络 ID，例如 `eip155:8453` |
| `paymentOptions[].asset` | 可选链上代币合约地址 |
| `paymentOptions[].payTo` | 可选 Waffo 平台收款钱包地址 |
| `paymentOptions[].decimals` | 可选 int32 代币精度；缺失/null 与 `0` 不同 |

SDK 保留所有选项，请显式选择目标网络，不假定第一项就是目标网络。所有新字段均可选；数组为空、缺失或 null 时没有可用收款选项。计算最小单位金额时，不能将缺失/null 的 decimals 当成零。响应仅公开 `paymentOptions`；顶层 `network`、`asset`、`payTo` 及其类型化访问方法已移除。这是有意的 SDK 公开 API 变更。本次为 Java/Node 3.3.0、Go 2.3.0、Python 0.7.0b0、PHP 0.5.0 准备；Go 公开导入保持 `github.com/waffo-com/waffo-go/v2`。这些小版本号有意包含此处说明的 Wallet 源码破坏性变更，不承诺该响应模型向后兼容。

Go 调用方需将旧字段引用、带字段名和位置初始化迁移到 `wallet.WalletInquiryData{PaymentOptions: []wallet.PaymentOption{...}}`。由于字段为 slice，`WalletInquiryData` 不再可比较，`==`/`!=` 和作为 map key 的代码也无法编译。请按所需选项字段显式比较。这些属于公开 API 破坏性变更，与观测到的接口流量无关。
<!-- sdk-sync:end:%E9%92%B1%E5%8C%85%E5%9C%B0%E5%9D%80%E6%9F%A5%E8%AF%A2%E7%A4%BA%E4%BE%8B -->

## Webhook 处理

### 链式处理器

```go
handler := client.Webhook().
    OnPayment(func(n *core.PaymentNotification) {
        // 处理支付
    }).
    OnRefund(func(n *core.RefundNotification) {
        // 处理退款
    }).
    OnSubscriptionStatus(func(n *core.SubscriptionStatusNotification) {
        // 处理订阅状态
    }).
    OnSubscriptionPayment(func(n *core.SubscriptionStatusNotification) {
        // 处理订阅支付
    }).
    OnSubscriptionPeriodChanged(func(n *core.SubscriptionPeriodChangedNotification) {
        // 处理周期变更
    })
```

<!-- sdk-sync:start:Webhook%20%E9%80%9A%E7%9F%A5%E7%B1%BB%E5%9E%8B -->
### 通知类型

| 事件类型 | 处理方法 | 说明 |
|----------|----------|------|
| `PAYMENT_NOTIFICATION` | `onPayment()` | 支付结果通知（每次支付尝试都会触发，包括重试） |
| `REFUND_NOTIFICATION` | `onRefund()` | 退款结果通知 |
| `SUBSCRIPTION_STATUS_NOTIFICATION` | `onSubscriptionStatus()` | 订阅状态变更通知（订阅主记录状态变化时触发） |
| `SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION` | `onSubscriptionPeriodChanged()` | 订阅周期变更通知（每个周期的最终结果） |
| `SUBSCRIPTION_CHANGE_NOTIFICATION` | `onSubscriptionChange()` | 订阅变更（升降级）结果通知 |
| `SUBSCRIPTION_UPDATE_NOTIFICATION` | `onSubscriptionUpdate()` | 订阅调价 |
| `SUBSCRIPTION_CANCELLATION_SCHEDULE_NOTIFICATION` | `onSubscriptionCancellationSchedule()` | 预约、改期或撤销取消 |
<!-- sdk-sync:end:Webhook%20%E9%80%9A%E7%9F%A5%E7%B1%BB%E5%9E%8B -->

<!-- sdk-sync:start:%E8%AE%A2%E9%98%85%E9%80%9A%E7%9F%A5%E7%B1%BB%E5%9E%8B%E8%AF%B4%E6%98%8E -->
### 订阅通知类型说明

| 通知类型 | 触发条件 | 范围 | 包含重试事件 | 典型用途 |
|----------|----------|------|--------------|----------|
| `SUBSCRIPTION_STATUS_NOTIFICATION` | 订阅主记录状态变化 | 订阅级别 | 否 | 跟踪订阅生命周期：首次支付成功激活(ACTIVE)、取消(MERCHANT_CANCELLED, CHANNEL_CANCELLED)、首次支付失败关闭(CLOSE)等 |
| `SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION` | 订阅周期达到最终状态 | 周期级别 | 否（仅最终结果） | 只需要每个周期的最终结果，不需要中间重试事件 |
| `SUBSCRIPTION_CHANGE_NOTIFICATION` | 订阅变更（升降级）完成 | 变更请求级别 | 否（仅最终结果） | 跟踪订阅变更结果：SUCCESS 或 CLOSED |
| `SUBSCRIPTION_UPDATE_NOTIFICATION` | 订阅调价 | 订阅级别 | 否 | 核对金额，区分升降级 |
| `SUBSCRIPTION_CANCELLATION_SCHEDULE_NOTIFICATION` | 预约、改期或撤销取消 | 订阅级别 | 否 | 核对 `scheduledCancelAt`，撤销后可缺省 |
| `PAYMENT_NOTIFICATION` | 每次支付订单 | 支付订单级别 | 是（包含所有重试） | 需要每次支付尝试的完整详情，包括失败原因、时间戳、重试详情 |

调价和取消预约变化时订阅可保持 `ACTIVE`。这两类通知不触发状态回调。已按名称注册的回调仍然生效，同一事件最后注册的方法生效。未注册时返回签名失败应答。

> **选择指南**:
> - 如果只关心订阅激活/取消，使用 `SUBSCRIPTION_STATUS_NOTIFICATION`
> - 如果只关心每个周期的最终续费结果，使用 `SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION`
> - 如果只关心订阅变更（升降级）的最终结果，使用 `SUBSCRIPTION_CHANGE_NOTIFICATION`
> - 如果需要跟踪每次支付尝试（包括重试），使用 `PAYMENT_NOTIFICATION`

> **订阅变更（升降级）Webhook 说明**:
> 当订阅变更处理完成时，会触发以下通知：
> - `SUBSCRIPTION_CHANGE_NOTIFICATION`: 订阅变更完成时触发（SUCCESS 或 CLOSED）
> - `SUBSCRIPTION_STATUS_NOTIFICATION`: 原订阅状态变更为 `MERCHANT_CANCELLED` 时触发
> - `SUBSCRIPTION_STATUS_NOTIFICATION`: 新订阅状态变更为 `ACTIVE` 时触发
> - `PAYMENT_NOTIFICATION`: 如果升级需要补差价付款时触发
<!-- sdk-sync:end:%E8%AE%A2%E9%98%85%E9%80%9A%E7%9F%A5%E7%B1%BB%E5%9E%8B%E8%AF%B4%E6%98%8E -->

<!-- sdk-sync:start:Webhook%20%E9%80%9A%E7%9F%A5%E8%BD%BD%E8%8D%B7%E7%A4%BA%E4%BE%8B -->
### Webhook 通知载荷示例

支付结果可含 `originalAmount`、`mppInfo`。退款结果可含 `merchantId`、`merchantUserId`、`subscriptionInfo`。订阅通知可含 `scheduledCancelAt`，平台取消时可读取 `PLATFORM_CANCELLED` 及 `cancelReason`。

以下示例展示各通知类型的实际载荷结构。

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

对于 x402 稳定币支付，`PAYMENT_NOTIFICATION.result` 还会包含 `x402Info`，其中包括 `x402Request`、`paymentSignatureHeader` 和 `x402Response`。

#### SUBSCRIPTION_STATUS_NOTIFICATION / SUBSCRIPTION_PERIOD_CHANGED_NOTIFICATION

以上两种通知类型共享相同的载荷结构：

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
<!-- sdk-sync:end:Webhook%20%E9%80%9A%E7%9F%A5%E8%BD%BD%E8%8D%B7%E7%A4%BA%E4%BE%8B -->

<!-- sdk-sync:start:%E6%94%AF%E4%BB%98%E6%96%B9%E5%BC%8F%E7%B1%BB%E5%9E%8B -->
## 支付方式类型

### payMethodType 参考

| 类型 | 说明 | 示例 payMethodName |
|------|------|-------------------|
| `CREDITCARD` | 信用卡 | CC_VISA, CC_MASTERCARD, CC_AMEX, CC_JCB 等 |
| `DEBITCARD` | 借记卡 | DC_VISA, DC_MASTERCARD, DC_ELO 等 |
| `EWALLET` | 电子钱包 | GCASH, DANA, PROMPTPAY, GRABPAY 等 |
| `VA` | 虚拟账户 | BCA, BNI, BRI, MANDIRI 等 |
| `APPLEPAY` | Apple Pay | APPLEPAY |
| `GOOGLEPAY` | Google Pay | GOOGLEPAY |

### 使用示例

只指定类型，让用户在收银台页面选择：

```json
{"paymentInfo": {"payMethodType": "CREDITCARD"}}
```

指定具体支付方式：

```json
{"paymentInfo": {"payMethodType": "CREDITCARD", "payMethodName": "CC_VISA"}}
```

组合多种类型：

```json
{"paymentInfo": {"payMethodType": "CREDITCARD,DEBITCARD"}}
```

指定电子钱包渠道：

```json
{"paymentInfo": {"payMethodType": "EWALLET", "payMethodName": "GCASH"}}
```

> **注意**: 可用的 `ProductName`、`PayMethodType`、`PayMethodName` 值，商户可登录 [Waffo Portal](https://dashboard.waffo.com) 查看已签约的支付方式（首页 → 服务 → 收单）。
<!-- sdk-sync:end:%E6%94%AF%E4%BB%98%E6%96%B9%E5%BC%8F%E7%B1%BB%E5%9E%8B -->

## 配置 DNS 缓存 TTL

Waffo API 的 IP 地址不保证是固定的。为保障高可用性，Waffo 采用多网关架构并支持自动容灾切换——当某一网关服务商发生故障时，DNS 记录会更新以将流量路由至健康的网关。请确保您的 DNS 缓存配置不会过长地缓存 DNS 记录——否则在容灾切换期间，您的应用会继续向不可用的网关发送请求，直到缓存过期或进程重启。

**建议 TTL：60 秒或更短。**

### 应用层

**Java**：JVM 默认的 DNS 缓存 TTL 可能设置为**永久**（`-1`），即 IP 一旦解析就永不刷新。这是最常见的问题来源。通过设置安全属性 `networkaddress.cache.ttl` 来修改 TTL：

```java
// 设置 DNS 缓存 TTL 为 60 秒
java.security.Security.setProperty("networkaddress.cache.ttl", "60");
```

详见 [Java Networking Properties 文档](https://docs.oracle.com/en/java/javase/11/docs/api/java.base/java/net/doc-files/net-properties.html)。

**Node.js**：Node.js 默认**不缓存** DNS 结果（每次请求都触发 DNS 查询）。如果您使用了 DNS 缓存库（如 `cacheable-lookup`），请确保 TTL 设置为 **60 秒或更短**。

**Go**：Go 的 `net` 包默认**不缓存** DNS 结果。如果您使用了 DNS 缓存库（如 `dnscache`），请确保刷新间隔设置为 **60 秒或更短**。

### 基础设施 / 网关层

如果您的请求通过反向代理或负载均衡器访问 Waffo API，还需检查其 DNS 缓存行为——这与应用代码的配置是独立的：

- **Nginx**：默认情况下，Nginx **仅在启动时**解析 DNS 并永久缓存结果。您必须显式配置 `resolver` 并设置 TTL：
  ```nginx
  resolver 8.8.8.8 valid=60s;
  set $backend "api.waffo.com";
  proxy_pass https://$backend;
  ```
  注意：`proxy_pass` 中必须使用变量才能触发重新解析；硬编码的主机名只会解析一次。

- **AWS ALB / 云负载均衡器**：大多数云负载均衡器会自动处理 DNS 重新解析。请查阅您的云服务商文档进行确认。

- **CDN / API 网关**：如果您通过 Cloudflare、AWS API Gateway 或类似服务路由流量，请确保其 DNS TTL 设置符合您的需求。

<!-- sdk-sync:start:%E5%A4%84%E7%90%86%E6%96%B0%E5%A2%9E%20API%20%E5%AD%97%E6%AE%B5%20(ExtraParams) -->
## 处理新增 API 字段 (ExtraParams)

当 Waffo API 新增字段但 SDK 尚未更新时，可以使用 ExtraParams 功能访问这些字段，无需等待 SDK 更新。

### 从响应中读取未知字段

```go
// 未知响应字段只有在 Go 响应 DTO 增加对应类型字段后才能访问。
// 响应字段正式支持后，请升级 waffo-go。
```

### 在请求中发送额外字段

```go
// Go 中使用 ExtraParams 字段（types.ExtraParams = map[string]interface{}）
resp, err := client.Order().Create(ctx, &order.CreateOrderParams{
    PaymentRequestID: "REQ001",
    MerchantOrderID:  "ORDER001",
    // ... 其他必填字段
    ExtraParams: types.ExtraParams{
        "newField": "value",                      // 额外字段
        "nested":   map[string]interface{}{"key": 123}, // 嵌套对象
    },
}, nil)
```

### 重要提示

> **请及时升级 SDK**
>
> ExtraParams 是一个**临时解决方案**，用于在 SDK 更新前访问新增的 API 字段。
>
> **最佳实践：**
> 1. 定期查看 SDK 发布说明，了解新增字段支持
> 2. SDK 正式支持该字段后，请从 `getExtraParam("field")` 迁移到官方 getter（如 `getField()`）
> 3. 当您对已支持的字段使用 `getExtraParam()` 时，SDK 会输出警告日志
>
> **为什么要迁移？**
> - 官方 getter 提供类型安全
> - 更好的 IDE 自动补全和文档支持
> - 减少字段名拼写错误的风险
<!-- sdk-sync:end:%E5%A4%84%E7%90%86%E6%96%B0%E5%A2%9E%20API%20%E5%AD%97%E6%AE%B5%20(ExtraParams) -->

## 错误处理

### 错误类型

| 错误类型 | 错误码 | 描述 |
|----------|--------|------|
| `WaffoError` | `S0002` | 无效的公钥 |
| `WaffoError` | `S0003` | 请求数据签名失败 |
| `WaffoError` | `S0004` | 响应签名验证失败 |
| `WaffoError` | `S0005` | 请求序列化失败 |
| `WaffoError` | `S0006` | SDK 未知错误 |
| `WaffoError` | `S0007` | 无效的私钥 |
| `WaffoUnknownStatusError` | `S0001` | 网络错误，状态未知 |
| `WaffoUnknownStatusError` | `E0001` | 服务端返回未知状态 |

> `A0003` 等业务错误会原样保留在 `ApiResponse` 中，不会转换成 `S0004`。`S0004` 只表示 SDK 校验响应头 `X-SIGNATURE` 失败。

### 错误处理示例

```go
import (
    waffoErrors "github.com/waffo-com/waffo-go/v2/errors"
)

resp, err := client.Order().Create(ctx, params, nil)
if err != nil {
    if waffoErr, ok := err.(*waffoErrors.WaffoError); ok {
        fmt.Printf("Waffo 错误 [%s]: %s\n", waffoErr.ErrorCode, waffoErr.Message)
    }
    if unknownErr, ok := err.(*waffoErrors.WaffoUnknownStatusError); ok {
        // 可能需要幂等重试
        fmt.Printf("未知状态 [%s]: %s\n", unknownErr.ErrorCode, unknownErr.Message)
    }
    return
}

if !resp.IsSuccess() {
    fmt.Printf("API 错误: %s - %s\n", resp.GetCode(), resp.GetMessage())
}
```

### 错误码分类

错误码按首字母分类：

| 前缀 | 类别 | 说明 |
|------|------|------|
| **S** | SDK 内部错误 | SDK 客户端内部错误，如网络超时、签名失败等 |
| **A** | 商户相关 | 参数、签名、权限、合约问题 |
| **B** | 用户相关 | 用户状态、余额、授权问题 |
| **C** | 系统相关 | Waffo 系统或支付渠道问题 |
| **D** | 风控相关 | 风控拒绝 |
| **E** | 未知状态 | 服务器返回未知状态 |

<!-- sdk-sync:start:%E5%AE%8C%E6%95%B4%E9%94%99%E8%AF%AF%E7%A0%81%E8%A1%A8 -->
### 完整错误码表

#### SDK 内部错误 (Sxxxx)

| 错误码 | 说明 | 异常类型 | 处理建议 |
|--------|------|----------|----------|
| `S0001` | 网络错误 | `WaffoUnknownStatusError` | **状态未知**，需查询订单确认 |
| `S0002` | 无效公钥 | `WaffoError` | 检查公钥是否为有效的 Base64 编码 X509 格式 |
| `S0003` | RSA 签名失败 | `WaffoError` | 检查私钥格式是否正确 |
| `S0004` | 响应签名验证失败 | `ApiResponse.error()` | 检查 Waffo 公钥配置，联系 Waffo |
| `S0005` | 请求序列化失败 | `ApiResponse.error()` | 检查请求参数格式 |
| `S0006` | SDK 未知错误 | `ApiResponse.error()` | 检查日志，联系技术支持 |
| `S0007` | 无效私钥 | `WaffoError` | 检查私钥是否为有效的 Base64 编码 PKCS8 格式 |

> **重要**: `S0001` 和 `E0001`（服务器返回）表示**未知状态**。不要直接关闭订单！应调用查询 API 或等待 Webhook 确认实际状态。

#### 商户相关错误 (Axxxxx)

| 错误码 | 说明 | HTTP 状态 |
|--------|------|-----------|
| `0` | 成功 | 200 |
| `A0001` | 无效 API Key | 401 |
| `A0002` | 无效签名 | 401 |
| `A0003` | 参数验证失败 | 400 |
| `A0004` | 权限不足 | 401 |
| `A0005` | 商户限额已超 | 400 |
| `A0006` | 商户状态异常 | 400 |
| `A0007` | 不支持的交易币种 | 400 |
| `A0008` | 交易金额超限 | 400 |
| `A0009` | 订单不存在 | 400 |
| `A0010` | 商户合约不允许此操作 | 400 |
| `A0011` | 幂等参数不匹配 | 400 |
| `A0012` | 商户账户余额不足 | 400 |
| `A0013` | 订单已支付，无法取消 | 400 |
| `A0014` | 退款规则不允许退款 | 400 |
| `A0015` | 支付渠道不支持取消 | 400 |
| `A0016` | 支付渠道拒绝取消 | 400 |
| `A0017` | 支付渠道不支持退款 | 400 |
| `A0018` | 支付方式与商户合约不匹配 | 400 |
| `A0019` | 因拒付争议无法退款 | 400 |
| `A0020` | 支付金额超过单笔限额 | 400 |
| `A0021` | 累计支付金额超过日限额 | 400 |
| `A0022` | 存在多个产品，需指定产品名称 | 400 |
| `A0023` | Token 已过期，无法创建订单 | 400 |
| `A0024` | 汇率已过期，无法处理订单 | 400 |
| `A0025` | 周期数必须大于 1 | 400 |
| `A0026` | 不支持的结账语言 | 400 |
| `A0027` | 退款次数已达上限（50次） | 400 |
| `A0028` | 订阅仍在处理中或已失败，管理 URL 不可用 | 400 |
| `A0029` | 商户提供的卡数据无效 | 400 |
| `A0030` | 卡 BIN 未找到 | 400 |
| `A0031` | 不支持的卡组织或卡类型 | 400 |
| `A0032` | 无效的支付 Token 数据 | 400 |
| `A0033` | 多个同名支付方式，需指定国家 | 400 |
| `A0034` | 商户提供的订单过期时间已过 | 400 |
| `A0035` | 当前订单不支持捕获操作 | 400 |
| `A0036` | 当前订单状态不允许捕获操作 | 400 |
| `A0037` | 用户支付 Token 无效或已过期 | 400 |
| `A0038` | MIT 交易需要已验证的用户支付 Token | 400 |
| `A0039` | 订单已被拒付预防服务退款 | 400 |
| `A0040` | 订单不能并发创建 | 400 |
| `A0041` | 拒付不存在 | 400 |
| `A0042` | 拒付状态已是最终状态 | 400 |
| `A0043` | 当前状态不允许提交证据 | 400 |
| `A0044` | 文件不存在 | 400 |
| `A0045` | MIT 交易无法处理，tokenId 状态未验证 | 400 |
| `A0046` | 访问被拒绝：请求 IP 不在白名单中 | 401 |
| `A0047` | 收银台页面语言格式无效；必须符合 IETF BCP 47：两位 ISO 639-1 语言代码、可选四位 ISO 15924 文字代码，以及可选两位 ISO 3166-1 alpha-2 地区代码 | 400 |
| `A0048` | 上一次套餐变更仍在支付中；请等待支付流程结束后再切换套餐 | 400 |
| `A0049` | 上一次套餐变更正在取消；请稍后重试 | 400 |
| `A0050` | 上一次套餐变更已支付成功；请基于最新生效套餐发起新的变更 | 400 |
| `A0051` | 申报税额与该订单计算出的税额不一致 | 400 |
| `A0052` | 没有可用支付方式支持该订单的申报税额 | 400 |
| `A0053` | 缺少校验申报税额所需的账单信息 | 400 |
| `A0054` | 该订阅已有另一个套餐变更请求正在处理中；请稍后重试 | 400 |
| `A0055` | 订阅正在修改中；请稍后重试 | 400 |
| `A0056` | `scheduledCancelAt` 必须晚于当前时间，且不晚于订阅结束时间 | 400 |
| `A0058` | 该订阅已有计划取消；请先恢复订阅，再修改套餐或金额 | 400 |
| `A0059` | 该订阅已有计划取消；请先恢复订阅，再立即取消 | 400 |
| `A0060` | 计划取消已到达生效时间，无法再重新排期 | 400 |
| `A0061` | 商户无权发起 MIT | 400 |
| `A0062` | 该订阅不支持计划取消 | 400 |
| `A0063` | 支付会话无效或已过期，请创建新会话 | 400 |
| `A0064` | 该支付请求号已有订单，请使用新的请求号创建会话 | 400 |
| `A0065` | 确认令牌已失效，请重新加载支付会话后重试 | 400 |
| `A0066` | 该支付会话已提交，请创建新会话 | 400 |
| `A0067` | 缺少必填字段，请补全后重试 | 400 |
| `A0068` | 创建支付会话时不得发送卡数据和钱包支付令牌，Element SDK 会在确认支付时提交这些信息 | 400 |
| `A0069` | 该支付方式不支持支付前校验 | 400 |
| `A0070` | 支付会话的价格已变化，请刷新会话后重试 | 400 |
| `A0071` | 智能体支付凭据无效或与订单不匹配。请勿使用相同凭据重试。 | 400 |
| `A0072` | 智能体支付凭据已过期。请请求新的支付挑战后重试。 | 400 |
| `A0073` | 本期上一笔还款仍在支付中。请等待支付流程结束后再发起新的还款。 | 400 |
| `A0074` | 本期上一笔还款正在取消中。请稍后重试。 | 400 |
| `A0075` | 本期上一笔还款已支付成功。本期无需再还款。 | 400 |
| `A0076` | 上次增购席位已支付成功，请按最新订阅金额重新发起增购 | 400 |
| `A0077` | 上次增购席位仍在支付中，请等支付结束后再发起增购 | 400 |
| `A0078` | 上次增购席位正在取消，请稍后重试 | 400 |
| `A0079` | 此支付 session 没有卡支付方式，因此无法使用卡 tokenization session。 | 400 |
| `A0080` | 该支付方式没有支持商户发起扣款（MIT）的支付渠道 | 400 |
| `A0081` | 客户争议不存在 | 400 |
| `A0082` | 商户无权关闭客户争议 | 400 |
| `A0083` | 当前状态不允许关闭争议 | 400 |
| `A0085` | 优惠资源不存在 | 400 |
| `A0086` | 优惠资源当前状态不允许此操作 | 400 |
| `A0087` | 优惠码已存在 | 400 |
| `A0088` | 优惠配置或限制拒绝了该请求 | 400 |
| `A0089` | 订阅下有正在支付的订单，暂时无法取消订阅，请稍后重试 | 400 |
| `A0090` | 订阅正在取消，请稍后重试 | 400 |
| `A0091` | 附件数量超限 | 400 |
| `A0092` | 单个附件大小超限 | 400 |
| `A0093` | 附件总大小超限 | 400 |
| `A0094` | 不支持该附件格式 | 400 |
| `A0095` | 客户争议正在处理中，请稍后重试 | 400 |
| `A0096` | 清算机构正在审核此拒付，商户无需操作。审核结束后将收到结果通知 | 400 |
| `A0097` | 下次扣款前 72 小时内无法执行此操作。请等待本次付款完成。 | 400 |
| `A0098` | 此操作已不可用。 | 400 |
| `A0099` | 订阅正在等待用户授权。授权完成后才能执行计划取消或恢复操作。 | 400 |

#### 用户相关错误 (Bxxxxx)

| 错误码 | 说明 | HTTP 状态 |
|--------|------|-----------|
| `B0001` | 用户状态异常 | 400 |
| `B0002` | 用户限额已超 | 400 |
| `B0003` | 用户余额不足 | 400 |
| `B0004` | 用户未在超时时间内支付 | 400 |
| `B0005` | 用户授权失败 | 400 |
| `B0006` | 无效的手机号码 | 400 |
| `B0007` | 无效的邮箱格式 | 400 |
| `B0008` | Auth code 无效 | 400 |
| `B0009` | Auth code 已过期 | 400 |
| `B0010` | Auth code 已被使用 | 400 |
| `B0011` | Access token 无效 | 400 |
| `B0012` | Access token 已过期 | 400 |
| `B0013` | Access token 不存在 | 400 |
| `B0014` | 卡片未激活 | 400 |
| `B0015` | 卡片已关闭 | 400 |
| `B0016` | 卡号无效 | 400 |

#### 系统相关错误 (Cxxxxx)

| 错误码 | 说明 | HTTP 状态 |
|--------|------|-----------|
| `C0001` | 系统错误 | 500 |
| `C0002` | 商户合约无效 | 500 |
| `C0003` | 订单状态无效，无法继续处理 | 500 |
| `C0004` | 订单信息不匹配 | 500 |
| `C0005` | 支付渠道拒绝 | 503 |
| `C0006` | 支付渠道错误 | 503 |
| `C0007` | 支付渠道维护中 | 503 |

#### 风控相关错误 (Dxxxxx)

| 错误码 | 说明 | HTTP 状态 |
|--------|------|-----------|
| `D0001` | 风控拒绝 | 406 |
| `D0002` | 风控交易限额 | 406 |

#### 未知状态错误 (Exxxxx)

| 错误码 | 说明 | HTTP 状态 |
|--------|------|-----------|
| `E0001` | 未知状态（需查询或等待回调） | 500 |

> **注意**: 收到 `E0001` 错误码时，表示交易状态未知。**不要直接关闭订单**，应调用查询 API 确认实际状态，或等待 Webhook 回调通知。
<!-- sdk-sync:end:%E5%AE%8C%E6%95%B4%E9%94%99%E8%AF%AF%E7%A0%81%E8%A1%A8 -->

<!-- sdk-sync:start:%E7%8E%AF%E5%A2%83%20URL -->
### 环境 URL

| 环境 | Base URL | 说明 |
|------|----------|------|
| `SANDBOX` | `https://api-sandbox.waffo.com` | 测试环境 |
| `PRODUCTION` | `https://api.waffo.com` | 生产环境 |
<!-- sdk-sync:end:%E7%8E%AF%E5%A2%83%20URL -->

<!-- sdk-sync:start:%E8%B6%85%E6%97%B6%E9%85%8D%E7%BD%AE%E5%BB%BA%E8%AE%AE -->
### 超时配置建议

| 操作类型 | 连接超时 | 读取超时 | 说明 |
|----------|----------|----------|------|
| 创建订单 | 5s | 30s | 推荐值 |
| 创建订阅 | 5s | 30s | 推荐值 |
| 退款操作 | 5s | 30s | 推荐值 |
| 查询操作 | 5s | 15s | 可以更短 |
<!-- sdk-sync:end:%E8%B6%85%E6%97%B6%E9%85%8D%E7%BD%AE%E5%BB%BA%E8%AE%AE -->

<!-- sdk-sync:start:%E8%BF%9E%E6%8E%A5%E6%B1%A0%E5%BB%BA%E8%AE%AE -->
### 连接池建议

| 场景 | 最大连接数 | 单路由最大连接数 | 说明 |
|------|-----------|------------------|------|
| 低流量（< 10 QPS） | 20 | 10 | 默认配置即可 |
| 中等流量（10-100 QPS） | 50 | 20 | 可考虑 OkHttp |
| 高流量（> 100 QPS） | 100-200 | 50 | 可考虑 Apache HttpClient |
<!-- sdk-sync:end:%E8%BF%9E%E6%8E%A5%E6%B1%A0%E5%BB%BA%E8%AE%AE -->

<!-- sdk-sync:start:%E6%9B%B4%E6%96%B0%E8%AE%A2%E9%98%85 -->
#### 更新订阅

在不重新授权的情况下更新生效订阅的计费金额。提供 `subscriptionRequest` 或 `subscriptionId`。需要立即收取增购补差时传入 `topupInfo`，更新后的计费金额从下一个计费周期生效。

```go
resp, err := client.Subscription().Update(ctx, &subscription.UpdateSubscriptionParams{
    SubscriptionID: "subscription_id",
    Amount:         "129.00", // 下一计费周期起的新每期金额
    ProductInfo: &subscription.UpdateProductInfo{
        TrialPeriodAmount: "0",
        ScheduledAmounts: []subscription.ScheduledAmount{
            {Period: "2", Amount: "99.00"}, // 按期覆盖金额
            {Period: "3", Amount: "129.00"},
        },
    },
    TopupInfo: &subscription.SubscriptionUpdateTopupInfo{
        TopupRequest:   "mimo-topup-001", // 本次补差的幂等键
        TopupAmount:    "30.00",           // 立即收取的补差金额
        Description:    "增购 3 个席位",
        OrderExpiredAt: "2030-01-01T00:00:00Z",
    },
}, nil)
if err != nil {
    log.Fatal(err)
}
if resp.IsSuccess() {
    data := resp.GetData()
    fmt.Printf("原金额: %s\n", data.PreviousAmount)
    fmt.Printf("新金额: %s\n", data.NewAmount)
    fmt.Printf("下一生效期数: %s\n", data.NextEffectivePeriod)
    fmt.Printf("补差订单: %s\n", data.TopupInfo.AcquiringOrderID)
    fmt.Printf("补差状态: %s\n", data.TopupInfo.TopupStatus)
}
```
<!-- sdk-sync:end:%E6%9B%B4%E6%96%B0%E8%AE%A2%E9%98%85 -->

<!-- sdk-sync:start:%E5%BC%80%E6%94%BE%E4%B8%9A%E5%8A%A1%E5%8F%96%E5%80%BC%E4%B8%8E%E8%87%AA%E5%AE%9A%E4%B9%89%E4%BA%8B%E4%BB%B6 -->
## 开放业务取值与自定义事件

业务字段接受任意字符串并保留原值，包括新增状态、币种、产品、周期及动作；已知常量仅提供便利取值。解析成功或 API code 成功不代表支付完成，商户仍须明确判断对应业务状态。

### 兼容读取协议原值

以下离线示例使用 SDK 的真实模型与访问方法。`FUTURE_STATUS` 是合成值，不代表服务端支持；解析或 API code 成功不代表业务成功。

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

`WebhookEventType` 和具体内置通知类型保留已知事件目录。未知事件只有精确注册后才执行商户代码，否则返回签名失败应答。接收回调前完成注册；映射属于实例、名称区分大小写、同名后注册覆盖。原五种事件使用对应专用方法，调价和预约取消变化也支持按名称注册。空白名称、无效回调和配置在注册时报 `S0006`，PHP 的非 callable 参数由语言抛 `TypeError`。

Java、Python、PHP 扩展回调须同步完成，PHP Promise/生成器回调不受支持。Python 在注册时拒绝 async 函数，意外返回 awaitable 时失败应答；Node.js 明确支持 Promise 回调。

以下完整示例以**未经修改的 UTF-8 原始报文文件**为首个参数，以 `WAFFO_WEBHOOK_SIGNATURE` 为请求签名。通过获授权配置提供 `WAFFO_API_KEY`、`WAFFO_PRIVATE_KEY`、`WAFFO_PUBLIC_KEY` 及 Java/Python 所需的 `WAFFO_MERCHANT_ID`。示例输出签名应答 header/body；实际 HTTP 适配器须以 HTTP 200 返回这些原始字节及 `X-SIGNATURE`。`EXAMPLE_CUSTOM_NOTIFICATION` 仅为离线示例名；须替换为真实事件，并按其契约编写业务动作。处理失败时抛异常、reject 或返回 error；Node.js 等待回调完成，Go 将 error/panic 转为失败应答。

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
<!-- sdk-sync:end:%E5%BC%80%E6%94%BE%E4%B8%9A%E5%8A%A1%E5%8F%96%E5%80%BC%E4%B8%8E%E8%87%AA%E5%AE%9A%E4%B9%89%E4%BA%8B%E4%BB%B6 -->

<!-- sdk-sync:start:%E6%94%AF%E4%BB%98%E4%B8%8E%E8%AE%A2%E9%98%85%20API%20%E5%AD%97%E6%AE%B5 -->
### 支付与订阅 API 字段

通过 SDK 的现有方法可以读写以下字段。响应字段按订单或订阅的实际情况返回。

| 方法 | 字段 |
|---|---|
| 创建与查询订单 | `paymentInfo.receiptTemplateId`、`paymentInfo.restrictAccessToken`、`paymentInfo.setupFutureUsage`、`mppInfo`。订阅支付订单的查询响应中，`subscriptionInfo` 可包含 `merchantRequest` 和 `subscriptionEvent`。 |
| 查询退款 | `merchantId`。 |
| 创建订阅 | `paymentTokenData`、`userInfo.userBrowserIp`、`userInfo.userAgent`、`paymentInfo.userPaymentAccessToken`、`paymentInfo.receiptTemplateId`、`paymentInfo.payMethodCountry`。 |
| 查询订阅、变更订阅与查询变更 | `paymentInfo.payMethodCountry`。变更请求还可以传 `paymentInfo.cashierLanguage`。订阅查询返回 `scheduledCancelAt`，传入 `paymentDetails: 1` 后，每期明细可包含 `topupDetails` 和 `repaymentDetails`。 |
| 取消订阅 | 请求与响应中的 `scheduledCancelAt`。 |
| 查询支付方式配置 | `payMethodDetails[].userCurrency`。 |

示例使用已初始化的客户端，以及一笔订阅支付订单的收单订单号。`subscriptionEvent` 的已知值包括 `PERIOD_CHARGE` 和 `USER_ADD_PAYMENT_METHOD`。 补差价支付通知使用 `TOPUP_CHARGE`。新增支付方式时 `period` 可以缺省。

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
<!-- sdk-sync:end:%E6%94%AF%E4%BB%98%E4%B8%8E%E8%AE%A2%E9%98%85%20API%20%E5%AD%97%E6%AE%B5 -->

<!-- sdk-sync:start:%E6%92%A4%E9%94%80%E9%A2%84%E7%BA%A6%E5%8F%96%E6%B6%88 -->
#### 撤销预约取消

在预约取消生效前调用 `resume`，撤销该预约。客户端可以从配置注入 `merchantId`。有效订阅即使没有预约也会返回 `ACTIVE`。请通过查订阅确认 `scheduledCancelAt` 已清空。已取消的订阅无法通过此接口恢复。

```go
resp, err := client.Subscription().Resume(ctx, &subscription.ResumeSubscriptionParams{
    SubscriptionID: "subscription_id",
}, nil)
if err != nil {
    log.Fatal(err)
}
```
<!-- sdk-sync:end:%E6%92%A4%E9%94%80%E9%A2%84%E7%BA%A6%E5%8F%96%E6%B6%88 -->

## 支持

- 📧 邮箱: sdk-support@waffo.com
- 📚 文档: [https://docs.waffo.com](https://docs.waffo.com)
- 🐛 问题反馈: [GitHub Issues](https://github.com/waffo-com/waffo-sdk/issues)

## 许可证

[MIT License](LICENSE)
