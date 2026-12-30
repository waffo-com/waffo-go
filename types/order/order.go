// Package order provides order-related types.
package order

import (
	"encoding/json"

	"github.com/waffo-com/waffo-go/v2/types"
	"github.com/waffo-com/waffo-go/v2/types/subscription"
)

// CreateOrderParams represents the parameters for creating an order.
type CreateOrderParams struct {
	PaymentRequestID   string        `json:"paymentRequestId"`
	MerchantOrderID    string        `json:"merchantOrderId"`
	OrderCurrency      string        `json:"orderCurrency"`
	OrderAmount        string        `json:"orderAmount"`
	UserCurrency       string        `json:"userCurrency,omitempty"`
	OrderDescription   string        `json:"orderDescription"`
	OrderRequestedAt   string        `json:"orderRequestedAt,omitempty"`
	OrderExpiredAt     string        `json:"orderExpiredAt,omitempty"`
	SuccessRedirectURL string        `json:"successRedirectUrl,omitempty"`
	FailedRedirectURL  string        `json:"failedRedirectUrl,omitempty"`
	CancelRedirectURL  string        `json:"cancelRedirectUrl,omitempty"`
	NotifyURL          string        `json:"notifyUrl"`
	ExtendInfo         string        `json:"extendInfo,omitempty"`
	MerchantInfo       *MerchantInfo `json:"merchantInfo,omitempty"`
	UserInfo           *UserInfo     `json:"userInfo"`
	GoodsInfo          *GoodsInfo    `json:"goodsInfo,omitempty"`
	PaymentInfo        *PaymentInfo  `json:"paymentInfo"`
	BrandInfo          *BrandInfo    `json:"brandInfo,omitempty"`
	CardInfo           *CardInfo     `json:"cardInfo,omitempty"`
	PaymentTokenData   string        `json:"paymentTokenData,omitempty"`
	RiskData           *RiskData     `json:"riskData,omitempty"`
	AddressInfo        *AddressInfo  `json:"addressInfo,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	ProductDetail *ProductDetail `json:"productDetail,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	AcqOrderExtSubscriptionInfo interface{} `json:"acqOrderExtSubscriptionInfo,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	ChannelID string `json:"channelId,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	InnerCardData interface{}       `json:"innerCardData,omitempty"`
	X402Info      *X402Info         `json:"x402Info,omitempty"`
	PromotionInfo *PromotionInfo    `json:"promotionInfo,omitempty"`
	ExtraParams   types.ExtraParams `json:"extraParams,omitempty"`
	MPPInfo       *MPPInfo          `json:"mppInfo,omitempty"`
}

// BrandInfo represents cashier brand display information.
type BrandInfo struct {
	CashierLogoURL         string `json:"cashierLogoUrl,omitempty"`
	CashierDisplayName     string `json:"cashierDisplayName,omitempty"`
	CashierProductImageURL string `json:"cashierProductImageUrl,omitempty"`
}

// CardInfo represents card information for direct card payments.
type CardInfo struct {
	CardNumber      string `json:"cardNumber,omitempty"`
	CardExpiryYear  int    `json:"cardExpiryYear,omitempty"`
	CardExpiryMonth int    `json:"cardExpiryMonth,omitempty"`
	CardCvv         string `json:"cardCvv,omitempty"`
	CardHolderName  string `json:"cardHolderName,omitempty"`
	ThreeDsDecision string `json:"threeDsDecision,omitempty"`
}

// X402Info represents x402 stablecoin payment information for an order.
type X402Info struct {
	X402Request            bool   `json:"x402Request,omitempty"`
	PaymentSignatureHeader string `json:"paymentSignatureHeader,omitempty"`
	X402Response           string `json:"x402Response,omitempty"`
}

// PromotionInfo represents promotion/coupon information attached to an order.
type PromotionInfo struct {
	PromotionCode string `json:"promotionCode,omitempty"`
	CouponID      string `json:"couponId,omitempty"`
}

// ProductDetail represents legacy product details attached to an order.
// Deprecated: Retained for source compatibility; not in the current OpenAPI contract.
type ProductDetail struct {
	SubscriptionInfo *subscription.SubscriptionInfo `json:"subscriptionInfo,omitempty"`
}

// AcqOrderExtSubscriptionInfo represents legacy subscription extension information.
// Deprecated: Retained for source compatibility; not in the current OpenAPI contract.
type AcqOrderExtSubscriptionInfo struct {
	SubscriptionID    string `json:"subscriptionId,omitempty"`
	PeriodNo          int    `json:"periodNo,omitempty"`
	MerchantRequest   string `json:"merchantRequest,omitempty"`
	SubscriptionEvent string `json:"subscriptionEvent,omitempty"`
}

// WaffoTokenCardData represents legacy tokenized card data.
// Deprecated: Retained for source compatibility; not in the current OpenAPI contract.
type WaffoTokenCardData struct {
	CardBinDataList []CardBinData `json:"cardBinDataList,omitempty"`
	MaskedCardInfo  string        `json:"maskedCardInfo,omitempty"`
	CardBin         string        `json:"cardBin,omitempty"`
	CardExpiry      string        `json:"cardExpiry,omitempty"`
}

// CardBinData represents legacy card BIN metadata.
// Deprecated: Retained for source compatibility; not in the current OpenAPI contract.
type CardBinData struct {
	CardBin                  string   `json:"cardBin,omitempty"`
	CardScheme               string   `json:"cardScheme,omitempty"`
	CardBrand                string   `json:"cardBrand,omitempty"`
	CardType                 string   `json:"cardType,omitempty"`
	CardTypeList             []string `json:"cardTypeList,omitempty"`
	SubCardType              string   `json:"subCardType,omitempty"`
	CardIssuerName           string   `json:"cardIssuerName,omitempty"`
	CardIssuerCode           string   `json:"cardIssuerCode,omitempty"`
	CardIssueCountryCode     string   `json:"cardIssueCountryCode,omitempty"`
	CardIssueCountryCodeList []string `json:"cardIssueCountryCodeList,omitempty"`
	Status                   string   `json:"status,omitempty"`
	ExtendedInfo             string   `json:"extendedInfo,omitempty"`
}

// RiskData represents risk control auxiliary data.
type RiskData struct {
	UserType            string `json:"userType,omitempty"`
	UserCategory        string `json:"userCategory,omitempty"`
	UserLegalName       string `json:"userLegalName,omitempty"`
	UserDisplayName     string `json:"userDisplayName,omitempty"`
	UserRegistrationIP  string `json:"userRegistrationIp,omitempty"`
	UserLastSeenIP      string `json:"userLastSeenIp,omitempty"`
	UserIsNew           string `json:"userIsNew,omitempty"`
	UserIsFirstPurchase string `json:"userIsFirstPurchase,omitempty"`
}

// MerchantInfo represents merchant information.
type MerchantInfo struct {
	MerchantID    string `json:"merchantId,omitempty"`
	SubMerchantID string `json:"subMerchantId,omitempty"`
}

// UserInfo represents user information.
type UserInfo struct {
	UserID          string `json:"userId,omitempty"`
	UserEmail       string `json:"userEmail,omitempty"`
	UserPhone       string `json:"userPhone,omitempty"`
	UserCountryCode string `json:"userCountryCode,omitempty"`
	UserTerminal    string `json:"userTerminal,omitempty"`
	UserFirstName   string `json:"userFirstName,omitempty"`
	UserLastName    string `json:"userLastName,omitempty"`
	UserCreatedAt   string `json:"userCreatedAt,omitempty"`
	UserBrowserIP   string `json:"userBrowserIp,omitempty"`
	UserAgent       string `json:"userAgent,omitempty"`
	UserReceiptURL  string `json:"userReceiptUrl,omitempty"`
}

// PaymentInfo represents payment information.
type PaymentInfo struct {
	ProductName              string `json:"productName,omitempty"`
	PayMethodType            string `json:"payMethodType,omitempty"`
	PayMethodName            string `json:"payMethodName,omitempty"`
	PayMethodProperties      string `json:"payMethodProperties,omitempty"`
	PayMethodResponse        string `json:"payMethodResponse,omitempty"`
	PayMethodCountry         string `json:"payMethodCountry,omitempty"`
	PayMethodUserAccountType string `json:"payMethodUserAccountType,omitempty"`
	PayMethodUserAccountNo   string `json:"payMethodUserAccountNo,omitempty"`
	PayOption                string `json:"payOption,omitempty"`
	CashierLanguage          string `json:"cashierLanguage,omitempty"`
	CashierAppearance        string `json:"cashierAppearance,omitempty"`
	UserPaymentAccessToken   string `json:"userPaymentAccessToken,omitempty"`
	CaptureMode              string `json:"captureMode,omitempty"`
	MerchantInitiatedMode    string `json:"merchantInitiatedMode,omitempty"`
	ReceiptTemplateID        string `json:"receiptTemplateId,omitempty"`
	SetupFutureUsage         *bool  `json:"setupFutureUsage,omitempty"`
	RestrictAccessToken      *bool  `json:"restrictAccessToken,omitempty"`
}

// GoodsInfo represents goods information.
type GoodsInfo struct {
	GoodsID          string `json:"goodsId,omitempty"`
	GoodsName        string `json:"goodsName,omitempty"`
	GoodsCategory    string `json:"goodsCategory,omitempty"`
	GoodsURL         string `json:"goodsUrl,omitempty"`
	AppName          string `json:"appName,omitempty"`
	SkuName          string `json:"skuName,omitempty"`
	GoodsUniquePrice string `json:"goodsUniquePrice,omitempty"`
	GoodsQuantity    int    `json:"goodsQuantity,omitempty"`
}

// AddressInfo represents address information.
type AddressInfo struct {
	ShippingAddress    *Address `json:"shippingAddress,omitempty"`
	BillingAddress     *Address `json:"billingAddress,omitempty"`
	Address            string   `json:"address,omitempty"`
	City               string   `json:"city,omitempty"`
	Region             string   `json:"region,omitempty"`
	Postcode           string   `json:"postcode,omitempty"`
	AddressCountryCode string   `json:"addressCountryCode,omitempty"`
}

// Address represents a physical address.
type Address struct {
	Country    string `json:"country,omitempty"`
	State      string `json:"state,omitempty"`
	City       string `json:"city,omitempty"`
	Address1   string `json:"address1,omitempty"`
	Address2   string `json:"address2,omitempty"`
	PostalCode string `json:"postalCode,omitempty"`
}

// CreateOrderData represents the response data for order creation.
type CreateOrderData struct {
	PaymentRequestID string    `json:"paymentRequestId,omitempty"`
	MerchantOrderID  string    `json:"merchantOrderId,omitempty"`
	AcquiringOrderID string    `json:"acquiringOrderId,omitempty"`
	OrderStatus      string    `json:"orderStatus,omitempty"`
	OrderAction      string    `json:"orderAction,omitempty"`
	X402Info         *X402Info `json:"x402Info,omitempty"`
	MPPInfo          *MPPInfo  `json:"mppInfo,omitempty"`
}

// OrderAction represents the action required for order processing.
type OrderAction struct {
	ActionType  string           `json:"actionType,omitempty"`
	WebURL      string           `json:"webUrl,omitempty"`
	DeeplinkURL string           `json:"deeplinkUrl,omitempty"`
	ActionData  *OrderActionData `json:"actionData,omitempty"`
}

// OrderActionData represents additional data for order action.
type OrderActionData struct {
	// Add fields as needed
}

// FetchRedirectURL returns the redirect URL from the order action.
// It parses the OrderAction JSON string and returns webUrl or deeplinkUrl.
func (d *CreateOrderData) FetchRedirectURL() string {
	if d.OrderAction == "" {
		return ""
	}

	// Parse the JSON string
	var action OrderAction
	if err := json.Unmarshal([]byte(d.OrderAction), &action); err != nil {
		return ""
	}

	// Return deeplink URL if action type is DEEPLINK and it's available
	if action.ActionType == "DEEPLINK" && action.DeeplinkURL != "" {
		return action.DeeplinkURL
	}

	// Otherwise return web URL
	return action.WebURL
}

// InquiryOrderParams represents the parameters for querying an order.
// Provide paymentRequestId or acquiringOrderId.
type InquiryOrderParams struct {
	PaymentRequestID string            `json:"paymentRequestId,omitempty"`
	AcquiringOrderID string            `json:"acquiringOrderId,omitempty"`
	ExtraParams      types.ExtraParams `json:"extraParams,omitempty"`
}

// InquiryOrderData represents the response data for order inquiry.
type InquiryOrderData struct {
	PaymentRequestID  string                         `json:"paymentRequestId,omitempty"`
	MerchantOrderID   string                         `json:"merchantOrderId,omitempty"`
	AcquiringOrderID  string                         `json:"acquiringOrderId,omitempty"`
	OrderStatus       string                         `json:"orderStatus,omitempty"`
	OrderAction       string                         `json:"orderAction,omitempty"`
	OrderCurrency     string                         `json:"orderCurrency,omitempty"`
	OrderAmount       string                         `json:"orderAmount,omitempty"`
	OriginalAmount    string                         `json:"originalAmount,omitempty"`
	FinalDealAmount   string                         `json:"finalDealAmount,omitempty"`
	OrderDescription  string                         `json:"orderDescription,omitempty"`
	MerchantInfo      *MerchantInfo                  `json:"merchantInfo,omitempty"`
	UserInfo          *UserInfo                      `json:"userInfo,omitempty"`
	GoodsInfo         *GoodsInfo                     `json:"goodsInfo,omitempty"`
	PaymentInfo       *PaymentInfo                   `json:"paymentInfo,omitempty"`
	AddressInfo       *AddressInfo                   `json:"addressInfo,omitempty"`
	OrderRequestedAt  string                         `json:"orderRequestedAt,omitempty"`
	OrderExpiredAt    string                         `json:"orderExpiredAt,omitempty"`
	OrderUpdatedAt    string                         `json:"orderUpdatedAt,omitempty"`
	OrderCompletedAt  string                         `json:"orderCompletedAt,omitempty"`
	RefundExpiryAt    string                         `json:"refundExpiryAt,omitempty"`
	CancelRedirectURL string                         `json:"cancelRedirectUrl,omitempty"`
	OrderFailedReason string                         `json:"orderFailedReason,omitempty"`
	ExtendInfo        string                         `json:"extendInfo,omitempty"`
	UserCurrency      string                         `json:"userCurrency,omitempty"`
	X402Info          *X402Info                      `json:"x402Info,omitempty"`
	SubscriptionInfo  *subscription.SubscriptionInfo `json:"subscriptionInfo,omitempty"`
	MPPInfo           *MPPInfo                       `json:"mppInfo,omitempty"`
}

// CancelOrderParams represents the parameters for canceling an order.
type CancelOrderParams struct {
	PaymentRequestID string            `json:"paymentRequestId,omitempty"`
	AcquiringOrderID string            `json:"acquiringOrderId,omitempty"`
	MerchantID       string            `json:"merchantId,omitempty"`
	OrderRequestedAt string            `json:"orderRequestedAt,omitempty"`
	ExtraParams      types.ExtraParams `json:"extraParams,omitempty"`
}

// CancelOrderData represents the response data for order cancellation.
type CancelOrderData struct {
	PaymentRequestID string `json:"paymentRequestId,omitempty"`
	MerchantOrderID  string `json:"merchantOrderId,omitempty"`
	AcquiringOrderID string `json:"acquiringOrderId,omitempty"`
	OrderStatus      string `json:"orderStatus,omitempty"`
}

// RefundOrderParams represents the parameters for refunding an order.
type RefundOrderParams struct {
	RefundRequestID       string            `json:"refundRequestId"`
	AcquiringOrderID      string            `json:"acquiringOrderId"`
	MerchantRefundOrderID string            `json:"merchantRefundOrderId,omitempty"`
	MerchantID            string            `json:"merchantId,omitempty"`
	RequestedAt           string            `json:"requestedAt,omitempty"`
	RefundAmount          string            `json:"refundAmount"`
	RefundReason          string            `json:"refundReason"`
	NotifyURL             string            `json:"refundNotifyUrl,omitempty"`
	ExtendInfo            string            `json:"extendInfo,omitempty"`
	RefundSource          string            `json:"refundSource,omitempty"`
	UserInfo              *RefundUserInfo   `json:"userInfo,omitempty"`
	ExtraParams           types.ExtraParams `json:"extraParams,omitempty"`
}

// RefundOrderData represents the response data for order refund.
type RefundOrderData struct {
	RefundRequestID        string `json:"refundRequestId,omitempty"`
	MerchantRefundOrderID  string `json:"merchantRefundOrderId,omitempty"`
	AcquiringOrderID       string `json:"acquiringOrderId,omitempty"`
	AcquiringRefundOrderID string `json:"acquiringRefundOrderId,omitempty"`
	RefundAmount           string `json:"refundAmount,omitempty"`
	RefundStatus           string `json:"refundStatus,omitempty"`
	RemainingRefundAmount  string `json:"remainingRefundAmount,omitempty"`
	RefundSource           string `json:"refundSource,omitempty"`
}

// CaptureOrderParams represents the parameters for capturing a pre-authorized payment.
type CaptureOrderParams struct {
	PaymentRequestID   string            `json:"paymentRequestId,omitempty"`
	AcquiringOrderID   string            `json:"acquiringOrderId,omitempty"`
	MerchantID         string            `json:"merchantId,omitempty"`
	CaptureRequestedAt string            `json:"captureRequestedAt,omitempty"`
	CaptureAmount      string            `json:"captureAmount"`
	ExtraParams        types.ExtraParams `json:"extraParams,omitempty"`
}

// CaptureOrderData represents the response data for order capture.
type CaptureOrderData struct {
	PaymentRequestID  string `json:"paymentRequestId,omitempty"`
	MerchantOrderID   string `json:"merchantOrderId,omitempty"`
	AcquiringOrderID  string `json:"acquiringOrderId,omitempty"`
	OrderStatus       string `json:"orderStatus,omitempty"`
	CompensateSuccess bool   `json:"compensateSuccess,omitempty"`
}

// RefundUserInfo represents user information required for refunds with specific payment methods.
type RefundUserInfo struct {
	UserType         string              `json:"userType,omitempty"`
	UserFirstName    string              `json:"userFirstName,omitempty"`
	UserMiddleName   string              `json:"userMiddleName,omitempty"`
	UserLastName     string              `json:"userLastName,omitempty"`
	Nationality      string              `json:"nationality,omitempty"`
	UserEmail        string              `json:"userEmail,omitempty"`
	UserPhone        string              `json:"userPhone,omitempty"`
	UserBirthDay     string              `json:"userBirthDay,omitempty"`
	UserIDType       string              `json:"userIDType,omitempty"`
	UserIDNumber     string              `json:"userIDNumber,omitempty"`
	UserIDIssueDate  string              `json:"userIDIssueDate,omitempty"`
	UserIDExpiryDate string              `json:"userIDExpiryDate,omitempty"`
	UserBankInfo     *RefundUserBankInfo `json:"userBankInfo,omitempty"`
}

// RefundUserBankInfo represents bank account information for refund user.
type RefundUserBankInfo struct {
	BankAccountNo string `json:"bankAccountNo,omitempty"`
	BankCode      string `json:"bankCode,omitempty"`
	BankName      string `json:"bankName,omitempty"`
	BankCity      string `json:"bankCity,omitempty"`
	BankBranch    string `json:"bankBranch,omitempty"`
}

// MPPInfo contains MPP stablecoin payment details.
type MPPInfo struct {
	MPPRequest          *bool  `json:"mppRequest,omitempty"`
	AuthorizationHeader string `json:"authorizationHeader,omitempty"`
	MPPResponse         string `json:"mppResponse,omitempty"`
}
