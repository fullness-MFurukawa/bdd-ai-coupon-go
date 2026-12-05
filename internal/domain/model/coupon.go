package model

import "time"

// Coupon はクーポンを表す。識別子は券種コードで、ポインタ *Coupon で扱う。
type Coupon struct {
	couponCode            CouponCode     // 券種コード
	minimumPurchaseAmount Money          // 最低購入金額
	maximumDiscountAmount Money          // 割引上限額
	expirationDate        ExpirationDate // 有効期限
}

// NewCoupon はクーポンを生成する。
// couponCode は券種コード、minimumPurchaseAmount は最低購入金額、
// maximumDiscountAmount は割引上限額、expirationDate は有効期限を表す。
// 戻り値は生成したクーポンである。
func NewCoupon(
	couponCode CouponCode,
	minimumPurchaseAmount Money,
	maximumDiscountAmount Money,
	expirationDate ExpirationDate,
) *Coupon {
	return &Coupon{
		couponCode:            couponCode,
		minimumPurchaseAmount: minimumPurchaseAmount,
		maximumDiscountAmount: maximumDiscountAmount,
		expirationDate:        expirationDate,
	}
}

// CouponCode は券種コードを返す。
// 戻り値はクーポンを識別する券種コードである。
func (c *Coupon) CouponCode() CouponCode {
	return c.couponCode
}

// MinimumPurchaseAmount は最低購入金額を返す。
// 戻り値は最低購入金額である。
func (c *Coupon) MinimumPurchaseAmount() Money {
	return c.minimumPurchaseAmount
}

// MaximumDiscountAmount は割引上限額を返す。
// 戻り値は割引上限額である。
func (c *Coupon) MaximumDiscountAmount() Money {
	return c.maximumDiscountAmount
}

// ExpirationDate は有効期限を返す。
// 戻り値は有効期限である。
func (c *Coupon) ExpirationDate() ExpirationDate {
	return c.expirationDate
}

// Equals は同一のクーポンかを判定する。券種コードが等しければ同一とみなす。
// other は比較するクーポンを表す。
// 戻り値は同一のクーポンである場合に true である。
func (c *Coupon) Equals(other *Coupon) bool {
	if other == nil {
		return false
	}
	return c.couponCode == other.couponCode
}

// IsSatisfiedBy は最低購入金額を満たすかを判定する。
// totalAmount は購入金額を表す。
// 戻り値は購入金額が最低購入金額以上である場合に true である。
func (c *Coupon) IsSatisfiedBy(totalAmount Money) bool {
	return !totalAmount.IsLessThan(c.minimumPurchaseAmount)
}

// IsValidOn はクーポンが有効期限内かを判定する。
// now は現在日時を表す。
// 戻り値はクーポンが有効期限内である場合に true である。
func (c *Coupon) IsValidOn(now time.Time) bool {
	return c.expirationDate.IsValidOn(now)
}
