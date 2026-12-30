// Package subscription provides subscription-related types.
package subscription

import (
	"encoding/json"
	"strings"

	"github.com/waffo-com/waffo-go/v2/types"
)

// SubscriptionInfo represents subscription information in payment order response and webhook notifications.
type SubscriptionInfo struct {
	SubscriptionRequest string `json:"subscriptionRequest,omitempty"`
	MerchantRequest     string `json:"merchantRequest,omitempty"`
	SubscriptionID      string `json:"subscriptionId,omitempty"`
	Period              string `json:"period,omitempty"`
	SubscriptionEvent   string `json:"subscriptionEvent,omitempty"`
}

// SubscriptionPromotionInfo represents promotion/coupon information attached to a subscription.
type SubscriptionPromotionInfo struct {
	PromotionCode string `json:"promotionCode,omitempty"`
	CouponID      string `json:"couponId,omitempty"`
}

// CreateSubscriptionParams represents the parameters for creating a subscription.
type CreateSubscriptionParams struct {
	SubscriptionRequest       string                     `json:"subscriptionRequest"`
	MerchantSubscriptionID    string                     `json:"merchantSubscriptionId"`
	Currency                  string                     `json:"currency"`
	Amount                    string                     `json:"amount"`
	PromotionInfo             *SubscriptionPromotionInfo `json:"promotionInfo,omitempty"`
	StartTime                 string                     `json:"startTime,omitempty"`
	UserCurrency              string                     `json:"userCurrency,omitempty"`
	ProductInfo               *ProductInfo               `json:"productInfo"`
	MerchantInfo              *SubscriptionMerchantInfo  `json:"merchantInfo,omitempty"`
	UserInfo                  *SubscriptionUserInfo      `json:"userInfo"`
	GoodsInfo                 *SubscriptionGoodsInfo     `json:"goodsInfo,omitempty"`
	AddressInfo               *SubscriptionAddressInfo   `json:"addressInfo,omitempty"`
	BrandInfo                 *SubscriptionBrandInfo     `json:"brandInfo,omitempty"`
	PaymentInfo               *SubscriptionPaymentInfo   `json:"paymentInfo"`
	RiskData                  *SubscriptionRiskData      `json:"riskData,omitempty"`
	RequestedAt               string                     `json:"requestedAt,omitempty"`
	OrderExpiredAt            string                     `json:"orderExpiredAt,omitempty"`
	SuccessRedirectURL        string                     `json:"successRedirectUrl,omitempty"`
	FailedRedirectURL         string                     `json:"failedRedirectUrl,omitempty"`
	CancelRedirectURL         string                     `json:"cancelRedirectUrl,omitempty"`
	SubscriptionManagementURL string                     `json:"subscriptionManagementUrl,omitempty"`
	NotifyURL                 string                     `json:"notifyUrl"`
	ExtendInfo                string                     `json:"extendInfo,omitempty"`
	Metadata                  string                     `json:"metadata,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	SubscriptionMode string `json:"subscriptionMode,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	AcqMerchant interface{} `json:"acqMerchant,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	AcqProduct interface{} `json:"acqProduct,omitempty"`
	// Deprecated: Legacy field retained for source compatibility; not in the current OpenAPI contract.
	AcqAgreements    []interface{}     `json:"acqAgreements,omitempty"`
	ExtraParams      types.ExtraParams `json:"extraParams,omitempty"`
	PaymentTokenData string            `json:"paymentTokenData,omitempty"`
}

// ScheduledAmount represents a scheduled amount for a specific subscription period.
type ScheduledAmount struct {
	Period string `json:"period,omitempty"`
	Amount string `json:"amount,omitempty"`
}

// ProductInfo represents product/billing configuration.
type ProductInfo struct {
	Description         string            `json:"description"`                   // REQUIRED, max 128
	PeriodType          string            `json:"periodType"`                    // REQUIRED, DAILY/WEEKLY/MONTHLY
	PeriodInterval      string            `json:"periodInterval"`                // REQUIRED, max 12
	NumberOfPeriod      string            `json:"numberOfPeriod,omitempty"`      // max 24
	TrialPeriodAmount   string            `json:"trialPeriodAmount,omitempty"`   // max 24
	NumberOfTrialPeriod string            `json:"numberOfTrialPeriod,omitempty"` // max 12
	TrialPeriodType     string            `json:"trialPeriodType,omitempty"`     // DAILY/WEEKLY/MONTHLY
	TrialPeriodInterval string            `json:"trialPeriodInterval,omitempty"` // max 12
	StartDateTime       string            `json:"startDateTime,omitempty"`       // Response only, ISO 8601
	EndDateTime         string            `json:"endDateTime,omitempty"`         // Response only, ISO 8601
	NextPaymentDateTime string            `json:"nextPaymentDateTime,omitempty"` // Response only, ISO 8601
	CurrentPeriod       string            `json:"currentPeriod,omitempty"`       // Response only
	ScheduledAmounts    []ScheduledAmount `json:"scheduledAmounts,omitempty"`
}

// SubscriptionMerchantInfo represents merchant information for subscriptions.
type SubscriptionMerchantInfo struct {
	MerchantID    string `json:"merchantId,omitempty"`
	SubMerchantID string `json:"subMerchantId,omitempty"`
}

// SubscriptionUserInfo represents user information for subscriptions.
type SubscriptionUserInfo struct {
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
}

// SubscriptionGoodsInfo represents goods information for subscriptions.
type SubscriptionGoodsInfo struct {
	GoodsID          string `json:"goodsId,omitempty"`
	GoodsName        string `json:"goodsName,omitempty"`
	GoodsCategory    string `json:"goodsCategory,omitempty"`
	GoodsURL         string `json:"goodsUrl,omitempty"`
	AppName          string `json:"appName,omitempty"`
	SkuName          string `json:"skuName,omitempty"`
	GoodsUniquePrice string `json:"goodsUniquePrice,omitempty"`
	GoodsQuantity    int    `json:"goodsQuantity,omitempty"`
}

// SubscriptionAddressInfo represents address information for subscriptions.
type SubscriptionAddressInfo struct {
	Address            string               `json:"address,omitempty"`
	City               string               `json:"city,omitempty"`
	Region             string               `json:"region,omitempty"`
	Postcode           string               `json:"postcode,omitempty"`
	AddressCountryCode string               `json:"addressCountryCode,omitempty"`
	ShippingAddress    *SubscriptionAddress `json:"shippingAddress,omitempty"`
	BillingAddress     *SubscriptionAddress `json:"billingAddress,omitempty"`
}

// SubscriptionAddress represents a physical address.
type SubscriptionAddress struct {
	Country    string `json:"country,omitempty"`
	State      string `json:"state,omitempty"`
	City       string `json:"city,omitempty"`
	Address1   string `json:"address1,omitempty"`
	Address2   string `json:"address2,omitempty"`
	PostalCode string `json:"postalCode,omitempty"`
}

// SubscriptionBrandInfo represents cashier brand display information.
type SubscriptionBrandInfo struct {
	CashierLogoURL         string `json:"cashierLogoUrl,omitempty"`
	CashierDisplayName     string `json:"cashierDisplayName,omitempty"`
	CashierProductImageURL string `json:"cashierProductImageUrl,omitempty"`
}

// SubscriptionPaymentInfo represents payment information for subscriptions.
type SubscriptionPaymentInfo struct {
	ProductName              string `json:"productName,omitempty"`
	PayMethodType            string `json:"payMethodType,omitempty"`
	PayMethodName            string `json:"payMethodName,omitempty"`
	PayMethodProperties      string `json:"payMethodProperties,omitempty"`
	PayMethodPublicUid       string `json:"payMethodPublicUid,omitempty"`
	PayMethodUserAccessToken string `json:"payMethodUserAccessToken,omitempty"`
	PayMethodUserAccountType string `json:"payMethodUserAccountType,omitempty"`
	PayMethodUserAccountNo   string `json:"payMethodUserAccountNo,omitempty"`
	PayMethodResponse        string `json:"payMethodResponse,omitempty"`
	CashierLanguage          string `json:"cashierLanguage,omitempty"`
	CashierAppearance        string `json:"cashierAppearance,omitempty"`
	CashierLogoID            string `json:"cashierLogoId,omitempty"`
	UserPaymentAccessToken   string `json:"userPaymentAccessToken,omitempty"`
	ReceiptTemplateID        string `json:"receiptTemplateId,omitempty"`
	PayMethodCountry         string `json:"payMethodCountry,omitempty"`
}

// SubscriptionRiskData represents risk control data for subscriptions.
type SubscriptionRiskData struct {
	UserType            string `json:"userType,omitempty"`
	UserCategory        string `json:"userCategory,omitempty"`
	UserLegalName       string `json:"userLegalName,omitempty"`
	UserDisplayName     string `json:"userDisplayName,omitempty"`
	UserRegistrationIp  string `json:"userRegistrationIp,omitempty"`
	UserLastSeenIp      string `json:"userLastSeenIp,omitempty"`
	UserIsNew           string `json:"userIsNew,omitempty"`
	UserIsFirstPurchase string `json:"userIsFirstPurchase,omitempty"`
	DeviceType          string `json:"deviceType,omitempty"`
	DeviceId            string `json:"deviceId,omitempty"`
	DeviceTokenId       string `json:"deviceTokenId,omitempty"`
}

// CreateSubscriptionData represents the response data for subscription creation.
type CreateSubscriptionData struct {
	SubscriptionRequest     string `json:"subscriptionRequest,omitempty"`
	MerchantSubscriptionID  string `json:"merchantSubscriptionId,omitempty"`
	SubscriptionID          string `json:"subscriptionId,omitempty"`
	PayMethodSubscriptionID string `json:"payMethodSubscriptionId,omitempty"`
	SubscriptionStatus      string `json:"subscriptionStatus,omitempty"`
	SubscriptionAction      string `json:"subscriptionAction,omitempty"`
}

// FetchRedirectURL returns the redirect URL from the subscription action.
func (d *CreateSubscriptionData) FetchRedirectURL() string {
	if d.SubscriptionAction == "" {
		return ""
	}

	trimmed := strings.TrimSpace(d.SubscriptionAction)

	// If it looks like a URL, return directly
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return trimmed
	}

	// Try to parse as JSON and extract webUrl
	var action struct {
		WebURL      string `json:"webUrl"`
		DeeplinkURL string `json:"deeplinkUrl"`
	}
	if err := json.Unmarshal([]byte(trimmed), &action); err == nil {
		if action.WebURL != "" {
			return action.WebURL
		}
		if action.DeeplinkURL != "" {
			return action.DeeplinkURL
		}
	}

	return ""
}

// InquirySubscriptionParams represents the parameters for querying a subscription.
type InquirySubscriptionParams struct {
	SubscriptionRequest string            `json:"subscriptionRequest,omitempty"`
	SubscriptionID      string            `json:"subscriptionId,omitempty"`
	PaymentDetails      int               `json:"paymentDetails,omitempty"`
	ExtraParams         types.ExtraParams `json:"extraParams,omitempty"`
}

// InquirySubscriptionData represents the response data for subscription inquiry.
type InquirySubscriptionData struct {
	SubscriptionRequest       string                    `json:"subscriptionRequest,omitempty"`
	MerchantSubscriptionID    string                    `json:"merchantSubscriptionId,omitempty"`
	SubscriptionID            string                    `json:"subscriptionId,omitempty"`
	PayMethodSubscriptionID   string                    `json:"payMethodSubscriptionId,omitempty"`
	SubscriptionStatus        string                    `json:"subscriptionStatus,omitempty"`
	SubscriptionAction        string                    `json:"subscriptionAction,omitempty"`
	CancelReason              string                    `json:"cancelReason,omitempty"`
	Currency                  string                    `json:"currency,omitempty"`
	UserCurrency              string                    `json:"userCurrency,omitempty"`
	Amount                    string                    `json:"amount,omitempty"`
	ProductInfo               *ProductInfo              `json:"productInfo,omitempty"`
	MerchantInfo              *SubscriptionMerchantInfo `json:"merchantInfo,omitempty"`
	UserInfo                  *SubscriptionUserInfo     `json:"userInfo,omitempty"`
	PaymentInfo               *SubscriptionPaymentInfo  `json:"paymentInfo,omitempty"`
	RequestedAt               string                    `json:"requestedAt,omitempty"`
	UpdatedAt                 string                    `json:"updatedAt,omitempty"`
	FailedReason              string                    `json:"failedReason,omitempty"`
	SubscriptionManagementURL string                    `json:"subscriptionManagementUrl,omitempty"`
	ExtendInfo                string                    `json:"extendInfo,omitempty"`
	PaymentDetails            []PaymentDetail           `json:"paymentDetails,omitempty"`
	GoodsInfo                 *SubscriptionGoodsInfo    `json:"goodsInfo,omitempty"`
	AddressInfo               *SubscriptionAddressInfo  `json:"addressInfo,omitempty"`
	ScheduledCancelAt         string                    `json:"scheduledCancelAt,omitempty"`
}

// PaymentDetail represents one subscription payment detail returned by inquiry.
type PaymentDetail struct {
	AcquiringOrderID string `json:"acquiringOrderId,omitempty"`
	OrderCurrency    string `json:"orderCurrency,omitempty"`
	OrderAmount      string `json:"orderAmount,omitempty"`
	OrderStatus      string `json:"orderStatus,omitempty"`
	OrderUpdatedAt   string `json:"orderUpdatedAt,omitempty"`
	Period           string `json:"period,omitempty"`
	// Pointers preserve comparability for existing callers that use PaymentDetail as a map key.
	TopupDetails     *[]SubscriptionTopupDetail     `json:"topupDetails,omitempty"`
	RepaymentDetails *[]SubscriptionRepaymentDetail `json:"repaymentDetails,omitempty"`
}

// CancelSubscriptionParams represents the parameters for canceling a subscription.
type CancelSubscriptionParams struct {
	SubscriptionID    string            `json:"subscriptionId"`
	MerchantID        string            `json:"merchantId,omitempty"`
	RequestedAt       string            `json:"requestedAt,omitempty"`
	ExtraParams       types.ExtraParams `json:"extraParams,omitempty"`
	ScheduledCancelAt string            `json:"scheduledCancelAt,omitempty"`
}

// CancelSubscriptionData represents the response data for subscription cancellation.
type CancelSubscriptionData struct {
	MerchantSubscriptionID string `json:"merchantSubscriptionId,omitempty"`
	SubscriptionRequest    string `json:"subscriptionRequest,omitempty"`
	SubscriptionID         string `json:"subscriptionId,omitempty"`
	OrderStatus            string `json:"orderStatus,omitempty"`
	ScheduledCancelAt      string `json:"scheduledCancelAt,omitempty"`
}

// ResumeSubscriptionParams represents the parameters for revoking a scheduled cancellation.
type ResumeSubscriptionParams struct {
	SubscriptionID string            `json:"subscriptionId"`
	MerchantID     string            `json:"merchantId,omitempty"`
	ExtraParams    types.ExtraParams `json:"extraParams,omitempty"`
}

// ResumeSubscriptionData represents the response data for subscription resumption.
type ResumeSubscriptionData struct {
	MerchantSubscriptionID string `json:"merchantSubscriptionId,omitempty"`
	SubscriptionRequest    string `json:"subscriptionRequest,omitempty"`
	SubscriptionID         string `json:"subscriptionId,omitempty"`
	SubscriptionStatus     string `json:"subscriptionStatus,omitempty"`
}

// ManageSubscriptionParams represents the parameters for managing a subscription.
type ManageSubscriptionParams struct {
	SubscriptionID      string            `json:"subscriptionId,omitempty"`
	SubscriptionRequest string            `json:"subscriptionRequest,omitempty"`
	ExtraParams         types.ExtraParams `json:"extraParams,omitempty"`
}

// ManageSubscriptionData represents the response data for subscription management.
type ManageSubscriptionData struct {
	SubscriptionRequest    string `json:"subscriptionRequest,omitempty"`
	MerchantSubscriptionID string `json:"merchantSubscriptionId,omitempty"`
	SubscriptionID         string `json:"subscriptionId,omitempty"`
	ManagementURL          string `json:"managementUrl,omitempty"`
	ExpiredAt              string `json:"expiredAt,omitempty"`
	SubscriptionStatus     string `json:"subscriptionStatus,omitempty"`
}

// SubscriptionChangeProductInfo represents product info for subscription change.
type SubscriptionChangeProductInfo struct {
	Description         string            `json:"description"`
	PeriodType          string            `json:"periodType"`
	PeriodInterval      string            `json:"periodInterval"`
	Amount              string            `json:"amount"`
	NumberOfPeriod      string            `json:"numberOfPeriod,omitempty"`
	TrialPeriodAmount   string            `json:"trialPeriodAmount,omitempty"`
	NumberOfTrialPeriod string            `json:"numberOfTrialPeriod,omitempty"`
	TrialPeriodType     string            `json:"trialPeriodType,omitempty"`
	TrialPeriodInterval string            `json:"trialPeriodInterval,omitempty"`
	ScheduledAmounts    []ScheduledAmount `json:"scheduledAmounts,omitempty"`
}

// ChangeSubscriptionParams represents the parameters for changing a subscription.
type ChangeSubscriptionParams struct {
	SubscriptionRequest       string                          `json:"subscriptionRequest"`
	MerchantSubscriptionID    string                          `json:"merchantSubscriptionId,omitempty"`
	PromotionInfo             *SubscriptionPromotionInfo      `json:"promotionInfo,omitempty"`
	OriginSubscriptionRequest string                          `json:"originSubscriptionRequest"`
	RemainingAmount           string                          `json:"remainingAmount"`
	Currency                  string                          `json:"currency"`
	UserCurrency              string                          `json:"userCurrency,omitempty"`
	RequestedAt               string                          `json:"requestedAt"`
	StartTime                 string                          `json:"startTime,omitempty"`
	SuccessRedirectURL        string                          `json:"successRedirectUrl,omitempty"`
	FailedRedirectURL         string                          `json:"failedRedirectUrl,omitempty"`
	CancelRedirectURL         string                          `json:"cancelRedirectUrl,omitempty"`
	NotifyURL                 string                          `json:"notifyUrl"`
	SubscriptionManagementURL string                          `json:"subscriptionManagementUrl,omitempty"`
	ExtendInfo                string                          `json:"extendInfo,omitempty"`
	OrderExpiredAt            string                          `json:"orderExpiredAt,omitempty"`
	ProductInfoList           []SubscriptionChangeProductInfo `json:"productInfoList"`
	MerchantInfo              *SubscriptionMerchantInfo       `json:"merchantInfo"`
	UserInfo                  *SubscriptionUserInfo           `json:"userInfo"`
	GoodsInfo                 *SubscriptionGoodsInfo          `json:"goodsInfo"`
	AddressInfo               *SubscriptionAddressInfo        `json:"addressInfo,omitempty"`
	BrandInfo                 *SubscriptionBrandInfo          `json:"brandInfo,omitempty"`
	PaymentInfo               *SubscriptionPaymentInfo        `json:"paymentInfo"`
	RiskData                  *SubscriptionRiskData           `json:"riskData,omitempty"`
	ExtraParams               types.ExtraParams               `json:"extraParams,omitempty"`
}

// UpdateProductInfo represents product info supported by subscription update.
type UpdateProductInfo struct {
	TrialPeriodAmount string            `json:"trialPeriodAmount,omitempty"`
	ScheduledAmounts  []ScheduledAmount `json:"scheduledAmounts,omitempty"`
}

// SubscriptionUpdateTopupInfo represents a seat add-on top-up request.
type SubscriptionUpdateTopupInfo struct {
	TopupRequest   string `json:"topupRequest,omitempty"`
	TopupAmount    string `json:"topupAmount,omitempty"`
	Description    string `json:"description,omitempty"`
	OrderExpiredAt string `json:"orderExpiredAt,omitempty"`
}

// UpdateSubscriptionParams represents the parameters for updating a subscription.
type UpdateSubscriptionParams struct {
	SubscriptionRequest string                       `json:"subscriptionRequest,omitempty"`
	SubscriptionID      string                       `json:"subscriptionId,omitempty"`
	Amount              string                       `json:"amount,omitempty"`
	ProductInfo         *UpdateProductInfo           `json:"productInfo,omitempty"`
	TopupInfo           *SubscriptionUpdateTopupInfo `json:"topupInfo,omitempty"`
	ExtraParams         types.ExtraParams            `json:"extraParams,omitempty"`
}

// SubscriptionUpdateTopupData represents the accepted top-up order result.
type SubscriptionUpdateTopupData struct {
	AcquiringOrderID string `json:"acquiringOrderId,omitempty"`
	TopupRequest     string `json:"topupRequest,omitempty"`
	TopupAmount      string `json:"topupAmount,omitempty"`
	TopupStatus      string `json:"topupStatus,omitempty"`
	TopupAction      string `json:"topupAction,omitempty"`
}

// UpdateSubscriptionData represents the response data for subscription update.
type UpdateSubscriptionData struct {
	SubscriptionID            string                       `json:"subscriptionId,omitempty"`
	SubscriptionRequest       string                       `json:"subscriptionRequest,omitempty"`
	PreviousTrialPeriodAmount string                       `json:"previousTrialPeriodAmount,omitempty"`
	NewTrialPeriodAmount      string                       `json:"newTrialPeriodAmount,omitempty"`
	PreviousAmount            string                       `json:"previousAmount,omitempty"`
	NewAmount                 string                       `json:"newAmount,omitempty"`
	PreviousScheduledAmounts  []ScheduledAmount            `json:"previousScheduledAmounts,omitempty"`
	NewScheduledAmounts       []ScheduledAmount            `json:"newScheduledAmounts,omitempty"`
	NextEffectivePeriod       string                       `json:"nextEffectivePeriod,omitempty"`
	TopupInfo                 *SubscriptionUpdateTopupData `json:"topupInfo,omitempty"`
}

// ChangeSubscriptionData represents the response data for subscription change.
type ChangeSubscriptionData struct {
	OriginSubscriptionRequest string `json:"originSubscriptionRequest,omitempty"`
	SubscriptionRequest       string `json:"subscriptionRequest,omitempty"`
	MerchantSubscriptionID    string `json:"merchantSubscriptionId,omitempty"`
	SubscriptionChangeStatus  string `json:"subscriptionChangeStatus,omitempty"`
	SubscriptionAction        string `json:"subscriptionAction,omitempty"`
	SubscriptionID            string `json:"subscriptionId,omitempty"`
}

// FetchRedirectURL returns the redirect URL from the subscription action.
func (d *ChangeSubscriptionData) FetchRedirectURL() string {
	if d.SubscriptionAction == "" {
		return ""
	}

	trimmed := strings.TrimSpace(d.SubscriptionAction)

	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return trimmed
	}

	var action struct {
		WebURL string `json:"webUrl"`
	}
	if err := json.Unmarshal([]byte(trimmed), &action); err == nil && action.WebURL != "" {
		return action.WebURL
	}

	return ""
}

// ChangeInquiryParams represents the parameters for querying a subscription change.
type ChangeInquiryParams struct {
	OriginSubscriptionRequest string            `json:"originSubscriptionRequest"`
	SubscriptionRequest       string            `json:"subscriptionRequest"`
	ExtraParams               types.ExtraParams `json:"extraParams,omitempty"`
}

// ChangeInquiryData represents the response data for subscription change inquiry.
type ChangeInquiryData struct {
	SubscriptionRequest       string                          `json:"subscriptionRequest,omitempty"`
	OriginSubscriptionRequest string                          `json:"originSubscriptionRequest,omitempty"`
	MerchantSubscriptionID    string                          `json:"merchantSubscriptionId,omitempty"`
	SubscriptionID            string                          `json:"subscriptionId,omitempty"`
	SubscriptionChangeStatus  string                          `json:"subscriptionChangeStatus,omitempty"`
	SubscriptionAction        string                          `json:"subscriptionAction,omitempty"`
	RemainingAmount           string                          `json:"remainingAmount,omitempty"`
	Currency                  string                          `json:"currency,omitempty"`
	UserCurrency              string                          `json:"userCurrency,omitempty"`
	RequestedAt               string                          `json:"requestedAt,omitempty"`
	SubscriptionManagementURL string                          `json:"subscriptionManagementUrl,omitempty"`
	ExtendInfo                string                          `json:"extendInfo,omitempty"`
	OrderExpiredAt            string                          `json:"orderExpiredAt,omitempty"`
	ProductInfoList           []SubscriptionChangeProductInfo `json:"productInfoList,omitempty"`
	MerchantInfo              *SubscriptionMerchantInfo       `json:"merchantInfo,omitempty"`
	UserInfo                  *SubscriptionUserInfo           `json:"userInfo,omitempty"`
	GoodsInfo                 *SubscriptionGoodsInfo          `json:"goodsInfo,omitempty"`
	AddressInfo               *SubscriptionAddressInfo        `json:"addressInfo,omitempty"`
	PaymentInfo               *SubscriptionPaymentInfo        `json:"paymentInfo,omitempty"`
}

// SubscriptionTopupDetail represents a seat top-up accepted for a subscription period.
type SubscriptionTopupDetail struct {
	AcquiringOrderID string `json:"acquiringOrderId,omitempty"`
	TopupRequest     string `json:"topupRequest,omitempty"`
	TopupAmount      string `json:"topupAmount,omitempty"`
	OrderCurrency    string `json:"orderCurrency,omitempty"`
	OrderStatus      string `json:"orderStatus,omitempty"`
}

// SubscriptionRepaymentDetail represents a repayment order for a subscription period.
type SubscriptionRepaymentDetail struct {
	AcquiringOrderID string `json:"acquiringOrderId,omitempty"`
	RequestID        string `json:"requestId,omitempty"`
	RepaymentAmount  string `json:"repaymentAmount,omitempty"`
	OrderCurrency    string `json:"orderCurrency,omitempty"`
	OrderStatus      string `json:"orderStatus,omitempty"`
}
