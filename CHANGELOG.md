# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.5.0] - 2026-12-24

### Added

- Call `Resume` on the subscription resource to revoke a scheduled cancellation before it takes effect. Check the resulting schedule with subscription inquiry.
- Register `OnSubscriptionUpdate` for price changes and `OnSubscriptionCancellationSchedule` for scheduled cancellation changes. Existing exact-name registrations remain supported.
- Supply ordered access tokens and `restrictAccessToken` for checkout. An explicit false value allows other payment methods.
- Read original amounts and MPP receipts on payments, merchant and subscription details on refunds, and cancellation reasons and schedules on subscription notifications.
- Use `SubscriptionStatusPlatformCancelled` to distinguish a platform cancellation.

### Upgrade notes

- Switch unkeyed literals for `order.PaymentInfo`, `core.PaymentNotificationResult`, `core.RefundNotificationResult` and `core.SubscriptionNotificationResult` to named fields before upgrading. The new fields change the positional layout.

## [2.4.0] - 2026-11-25

### Added

- Expose subscription event details in order inquiry, scheduled cancellations, and top-up and repayment details in subscription inquiry.
- Expose MPP fields in order creation and inquiry, the merchant ID in refund inquiry, and user currency in payment method configuration.

## [2.3.0] - 2026-11-04

### Changed

- **Versioning exception:** this minor release intentionally includes the source-breaking Wallet response changes below. It does not provide backward compatibility for the old response model.

- Public imports remain `github.com/waffo-com/waffo-go/v2`. The Wallet model changes below still require source migration when upgrading within v2.
- `wallet.WalletInquiryData` now contains only `PaymentOptions []wallet.PaymentOption`; remove old `Network`, `Asset`, `PayTo` references and migrate keyed/positional literals. The slice makes the response non-comparable, so value `==`/`!=` and use as map keys no longer compile.

### Added

- Preserve every option's network, asset and receiving address. `Decimals *int32` distinguishes explicit zero from missing/null; no first-option fallback. Schema vectors, offline examples, response parsing and local HTTP contract E2E cover the new contract.


## [2.2.0] - 2026-10-21

### Added

- `OnEvent(string, func(json.RawMessage) error)` explicitly registers custom webhook names and receives the original verified body. Unknown unregistered events fail; custom errors and panics (including `panic(nil)`) return signed failure responses.


## [2.1.0] - 2026-09-04

### Added

- **Subscription top-up support**: Added typed `TopupInfo` request and response fields to `Subscription().Update()` for charging a current-period add-on while preserving the subscription billing schedule.

## [2.0.1] - 2026-07-29

### Fixed

- **Go v2 module path**: Public releases with major version 2 now use `github.com/waffo-com/waffo-go/v2`, as required by Go modules. The `v2.0.0` tag used the v1 module path and cannot be resolved through the Go proxy; use `v2.0.1` instead.

## [2.0.0] - 2026-07-29

### Changed

- **JSON-string fields now typed as `string`** (breaking): `order.CreateOrderParams.PaymentTokenData` and `merchant.InquiryMerchantConfigData.TotalDailyLimit` / `RemainingDailyLimit` / `TransactionLimit` are strings in the API contract, but were declared as a struct pointer and maps. Those forms failed to marshal/unmarshal against the API, so no working integration is affected. Parse the JSON string yourself where a structured value is needed.
- **Removed** the unusable `order.PaymentTokenData` struct, which existed only to type the field above.

### Fixed

- Cross-language schema validation now compares declared field *types* against openapi.json, not just json tag names, so a scalar contract field declared as a struct or map fails the gate.

## [1.6.0] - 2026-07-28

### Added

- **Pay method config details**: `PayMethodDetail` now exposes `PayMethodType`, `Currency`, `OrderAmountMin`, `OrderAmountMax`, and optional `RefundAllowed`. `CurrentStatus` can be empty when real-time availability is unavailable.

## [1.5.0] - 2026-07-17

### Added

- **Wallet and x402 support**: Added wallet address inquiry, x402 order data, promotion fields, and typed x402 payment webhook data.

### Fixed

- **Backward compatibility**: Kept deprecated legacy order and subscription fields/types available while aligning the active wire contract with the latest OpenAPI specification.
- **Schema drift detection**: Release validation now fails when the shared schema field vector is stale.

## [1.4.1] - 2026-07-06

### Fixed

- **`SubscriptionManagementURL` compatibility**: Kept `Subscription().Create()` backward compatible when `SubscriptionManagementURL` is omitted. The field remains supported, but the SDK no longer rejects existing payloads before sending the API call.

## [1.4.0] - 2026-05-13

### Added

- **Subscription update API**: Added `Subscription().Update()` with amount, trial period amount, and scheduled amount support.
- **Scheduled subscription amounts**: Added `ScheduledAmount` support for subscription create, change, update, and inquiry product info types.
- **Typed order extension helpers**: Added helper structs for subscription extension info, token card data, card BIN data, and product details while preserving compatibility for existing dynamic fields.

### Fixed

- **Order capture timestamp**: Auto-inject `CaptureRequestedAt` for `Order().Capture()` when omitted.
- **Schema field coverage**: Expanded schema field validation to cover required fields and nested subscription/order schemas.

## [1.3.2] - 2026-05-12

### Fixed

- **Webhook failure reason parsing**: `orderFailedReason`, `refundFailedReason`, and subscription `failedReason` now accept real callback payloads where the failure reason is delivered as a JSON-encoded string, while preserving map-like field access for existing Go callers.
- **Webhook failure callback coverage**: Added failed callback tests for payment, refund, and subscription webhook handling.

### Changed

- **Go E2E validation**: Refund E2E flows now use DANA, and sandbox-dependent branches now fail or skip explicitly instead of silently passing when a prerequisite state is unavailable.

## [1.3.1] - 2026-03-16

### Fixed

- **Go module proxy cache**: v1.3.0 was cached with incomplete code on Go proxy. This release contains the full v1.3.0 changes.

## [1.3.0] - 2026-03-14

### Fixed

- **Type alignment with openapi.json**: Aligned all SDK type fields with openapi.json definitions across order, subscription, refund, and merchant types
- **Endpoint path fixes**: Corrected `merchantConfig` and `payMethodConfig` API endpoint paths
- **`CaptureOrderParams`**: Replaced nested `MerchantInfo` wrapper with flat `MerchantID` field matching API schema
- **`InquiryPayMethodConfigParams`**: Replaced nested `MerchantInfo` wrapper with flat `MerchantID` field

### Added

- **Status constants**: Named constants for `RefundStatus`, `OrderStatus`, and `SubscriptionStatus` in `webhook_handler.go`, aligned with Java SDK enums and Node SDK union types
- **Capture E2E test**: Full manual capture flow test (create → pay → poll AUTHED_WAITING_CAPTURE → capture)
- **MerchantConfig E2E test**: Endpoint verification for merchant and payment method config APIs
- **Schema field validation**: Automated test to verify SDK types match openapi.json field definitions
- **README Go examples**: Added Go code examples to all README tabs blocks

## [1.2.2] - 2026-03-03

### Fixed

- **`RefundOrderParams`**: Corrected fields to match openapi.json. Added missing `AcquiringOrderID` and `RequestedAt` (auto-injected by SDK); replaced `MerchantInfo` with top-level `MerchantID` (correctly serializes as flat `merchantId`); renamed `MerchantOrderID`→`MerchantRefundOrderID` with correct json tag; fixed `NotifyURL` json tag from `notifyUrl` to `refundNotifyUrl`; removed `PaymentRequestID` (not in API schema); added `RefundUserInfo` and `RefundUserBankInfo` types
- **E2E tests**: Added `TestRefundWebhook_FullFlow` for full payment → refund → `REFUND_NOTIFICATION` webhook validation using DANA payment

## [1.2.1] - 2026-03-01

### Fixed

- **Webhook response format**: `BuildSuccessResponse()` now returns `{"message":"success"}` instead of `{"status":"success"}`. Waffo validates both HTTP 200 and the exact response body — the previous format caused Waffo to treat all webhook notifications as failed and retry indefinitely.

## [1.2.0] - 2026-02-24

### Added

- **Timestamp auto-injection**: `OrderRequestedAt` and `RequestedAt` fields are automatically set to current UTC time when not provided by the caller
- **`CancelOrderParams.OrderRequestedAt`**: Added missing required field per openapi.json
- **`utils/time_utils.go`**: New utility for generating ISO 8601 timestamps with 3-digit milliseconds

### Fixed

- **`injectMerchantID` pointer handling**: Fixed reflection to properly handle pointer-type `MerchantInfo` fields, including nil pointer initialization

## [1.1.0] - 2026-02-12

### Added

- **Webhook E2E tests**: Real sandbox webhook notification testing via cloudflared tunnel
- **Webhook notification restructuring**: Nested `{eventType, result}` structure aligned with Java SDK
- **Complete webhook type definitions**: 75+ fields added to PaymentNotification, RefundNotification, and SubscriptionNotification result structs

### Fixed

- **CancelSubscriptionParams**: Fixed parameter structure to match openapi.json (top-level `MerchantID` instead of nested `MerchantInfo`)

## [1.0.0] - 2026-02-04

### Added

- Initial release of Waffo Go SDK
- Order management (create, inquiry, cancel, refund)
- Subscription management (create, inquiry, cancel, change, changeInquiry)
- Refund query
- Merchant configuration query
- Payment method configuration query
- Webhook handling with signature verification
- RSA signing utilities (SHA256withRSA)
- Support for custom HTTP transport
- Zero runtime dependencies (uses Go standard library only)
- E2E test infrastructure with Playwright
- E2E tests for payment flow, subscription flow, refund, and subscription change

### Features

- **Runtime**: Go 1.20+
- **HTTP Client**: `net/http` (standard library)
- **JSON**: `encoding/json` (standard library)
- **Crypto**: `crypto/rsa`, `crypto/sha256` (standard library)
- **Framework Support**: Gin, Echo, Fiber, Chi adapters planned
