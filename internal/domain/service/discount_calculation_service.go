package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fullness-MFurukawa/bdd-ai-coupon-go/internal/domain/model"
)

// expiredErrorMessage は有効期限切れのエラーメッセージを表す。
const expiredErrorMessage = "このクーポンは有効期限が切れています"

// minimumPurchaseAmountErrorFormat は最低購入金額未満のエラーメッセージの書式を表す。
// %s には 3 桁ごとにカンマで区切った最低購入金額を埋め込む。
const minimumPurchaseAmountErrorFormat = "%s 円以上のお買い上げでご利用いただけます"

// couponAndPointsConflictErrorMessage は併用不可のエラーメッセージを表す。
const couponAndPointsConflictErrorMessage = "クーポンとポイントは併用できません"

// DiscountCalculationService は割引計算を表す。ポインタ *DiscountCalculationService で扱う。
type DiscountCalculationService struct{}

// NewDiscountCalculationService は割引計算を生成する。
// 戻り値は生成した割引計算である。
func NewDiscountCalculationService() *DiscountCalculationService {
	return &DiscountCalculationService{}
}

// Apply はクーポンを適用する。
// 現在日時を引数で受け取るのは、背景で指定された日時で有効期限を判定するためである。
// coupon はクーポン、cart は買い物かご、now は現在日時を表す。
// 適用できない場合は、買い物かごの状態を変更しない。
// 戻り値は適用結果と、買い物かごが返した *DomainError である。
func (s *DiscountCalculationService) Apply(
	coupon *model.Coupon,
	cart *model.Cart,
	now time.Time,
) (model.CouponApplicationResult, error) {
	// 有効期限と最低購入金額の両方を満たさない場合は、有効期限切れのメッセージを優先する
	if !coupon.IsValidOn(now) {
		return model.NewFailedCouponApplicationResult(expiredErrorMessage, cart.PaymentAmount()), nil
	}
	if !coupon.IsSatisfiedBy(cart.TotalAmount()) {
		minimumPurchaseAmount := formatWithComma(coupon.MinimumPurchaseAmount().Amount())
		return model.NewFailedCouponApplicationResult(
			fmt.Sprintf(minimumPurchaseAmountErrorFormat, minimumPurchaseAmount),
			cart.PaymentAmount(),
		), nil
	}
	discountAmount, maximumDiscountApplied := s.CalculateDiscount(coupon, cart)
	pointUsageCancelled := cart.IsUsingPoints()
	if err := cart.ApplyCoupon(coupon, discountAmount); err != nil {
		return model.CouponApplicationResult{}, err
	}
	return model.NewSuccessfulCouponApplicationResult(
		discountAmount,
		cart.PaymentAmount(),
		cart.MembershipRank().DiscountRate(),
		maximumDiscountApplied,
		pointUsageCancelled,
	), nil
}

// CalculateDiscount は割引額を計算する。
// 割引率の適用で 1 円未満を切り捨ててから割引上限額と比較し、超える場合だけ割引上限額とする。
// coupon はクーポン、cart は買い物かごを表す。
// 戻り値は割引額と、割引上限が適用されたかである。
func (s *DiscountCalculationService) CalculateDiscount(coupon *model.Coupon, cart *model.Cart) (model.Money, bool) {
	discountAmount := cart.MembershipRank().DiscountRate().ApplyTo(cart.TotalAmount())
	if coupon.MaximumDiscountAmount().IsLessThan(discountAmount) {
		return coupon.MaximumDiscountAmount(), true
	}
	return discountAmount, false
}

// UsePoints はポイントを利用する。クーポンとポイントは併用できないため、
// クーポンを適用中の場合は失敗した利用結果を返し、買い物かごの状態を変更しない。
// cart は買い物かご、points は利用ポイント、pointRate はポイントの換算率を表す。
// 戻り値はポイントの利用結果と、買い物かごが返した *DomainError である。
func (s *DiscountCalculationService) UsePoints(
	cart *model.Cart,
	points model.Points,
	pointRate model.PointRate,
) (model.PointUsageResult, error) {
	if cart.IsCouponApplied() {
		return model.NewFailedPointUsageResult(couponAndPointsConflictErrorMessage), nil
	}
	if err := cart.UsePoints(points, pointRate.ToMoney(points)); err != nil {
		return model.PointUsageResult{}, err
	}
	return model.NewSuccessfulPointUsageResult(), nil
}

// Cancel はクーポンを解除する。
// cart は買い物かごを表す。
// 戻り値は、クーポンを適用していない場合の *DomainError である。
func (s *DiscountCalculationService) Cancel(cart *model.Cart) error {
	return cart.CancelCoupon()
}

// CanApply はクーポンが使えるかを判定する。
// coupon はクーポン、cart は買い物かご、now は現在日時を表す。
// 戻り値はクーポンが使える場合に true である。
func (s *DiscountCalculationService) CanApply(coupon *model.Coupon, cart *model.Cart, now time.Time) bool {
	return coupon.IsValidOn(now) && coupon.IsSatisfiedBy(cart.TotalAmount())
}

// formatWithComma は金額を 3 桁ごとにカンマで区切った文字列に変換する。
// amount は円単位の金額を表す。
// 戻り値は 3 桁ごとにカンマで区切った文字列である（例: 5000 は "5,000"）。
func formatWithComma(amount int64) string {
	digits := strconv.FormatInt(amount, 10)
	var formatted strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			formatted.WriteByte(',')
		}
		formatted.WriteRune(digit)
	}
	return formatted.String()
}
