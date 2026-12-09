package model

// CouponApplicationResult は適用結果を表す。
// クーポンを使えないことは業務上の正常な結果であるため、エラーではなくこの型で返す。
type CouponApplicationResult struct {
	successful     bool   // 成否
	errorMessage   string // エラーメッセージ（成功時は空文字列）
	discountAmount Money  // 割引額
	paymentAmount  Money  // 支払金額

	appliedDiscountRate    DiscountRate // 適用された割引率
	maximumDiscountApplied bool         // 割引上限が適用されたか
	pointUsageCancelled    bool         // ポイントの利用が解除されたか
}

// NewSuccessfulCouponApplicationResult は成功した適用結果を生成する。
// discountAmount は割引額、paymentAmount は支払金額、appliedDiscountRate は適用された割引率、
// maximumDiscountApplied は割引上限が適用されたか、pointUsageCancelled はポイントの利用が解除されたかを表す。
// 戻り値は成功した適用結果であり、エラーメッセージは空文字列となる。
func NewSuccessfulCouponApplicationResult(
	discountAmount Money,
	paymentAmount Money,
	appliedDiscountRate DiscountRate,
	maximumDiscountApplied bool,
	pointUsageCancelled bool,
) CouponApplicationResult {
	return CouponApplicationResult{
		successful:             true,
		errorMessage:           "",
		discountAmount:         discountAmount,
		paymentAmount:          paymentAmount,
		appliedDiscountRate:    appliedDiscountRate,
		maximumDiscountApplied: maximumDiscountApplied,
		pointUsageCancelled:    pointUsageCancelled,
	}
}

// NewFailedCouponApplicationResult は失敗した適用結果を生成する。
// errorMessage はエラーメッセージ、paymentAmount は支払金額を表す。
// 戻り値は失敗した適用結果であり、割引額は 0 円となる。
func NewFailedCouponApplicationResult(errorMessage string, paymentAmount Money) CouponApplicationResult {
	return CouponApplicationResult{
		successful:     false,
		errorMessage:   errorMessage,
		discountAmount: Money{amount: 0},
		paymentAmount:  paymentAmount,
	}
}

// Successful は成否を返す。
// 戻り値はクーポンの適用に成功した場合に true である。
func (r CouponApplicationResult) Successful() bool {
	return r.successful
}

// ErrorMessage はエラーメッセージを返す。
// 戻り値はエラーメッセージであり、成功時は空文字列である。
func (r CouponApplicationResult) ErrorMessage() string {
	return r.errorMessage
}

// DiscountAmount は割引額を返す。
// 戻り値は割引額である。
func (r CouponApplicationResult) DiscountAmount() Money {
	return r.discountAmount
}

// PaymentAmount は支払金額を返す。
// 戻り値は支払金額である。
func (r CouponApplicationResult) PaymentAmount() Money {
	return r.paymentAmount
}

// AppliedDiscountRate は適用された割引率を返す。
// 戻り値は適用された割引率であり、失敗した場合は 0% である。
func (r CouponApplicationResult) AppliedDiscountRate() DiscountRate {
	return r.appliedDiscountRate
}

// MaximumDiscountApplied は割引上限が適用されたかを返す。
// 戻り値は割引上限が適用された場合に true である。
func (r CouponApplicationResult) MaximumDiscountApplied() bool {
	return r.maximumDiscountApplied
}

// PointUsageCancelled はポイントの利用が解除されたかを返す。
// 戻り値はクーポンの適用によってポイントの利用が解除された場合に true である。
func (r CouponApplicationResult) PointUsageCancelled() bool {
	return r.pointUsageCancelled
}
