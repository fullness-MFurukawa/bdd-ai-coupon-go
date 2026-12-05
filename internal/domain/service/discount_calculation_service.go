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
// 戻り値は適用結果である。
func (s *DiscountCalculationService) Apply(
	coupon *model.Coupon,
	cart *model.Cart,
	now time.Time,
) model.CouponApplicationResult {
	// 有効期限と最低購入金額の両方を満たさない場合は、有効期限切れのメッセージを優先する
	if !coupon.IsValidOn(now) {
		return model.NewFailedCouponApplicationResult(expiredErrorMessage, cart.TotalAmount())
	}
	if !coupon.IsSatisfiedBy(cart.TotalAmount()) {
		minimumPurchaseAmount := formatWithComma(coupon.MinimumPurchaseAmount().Amount())
		return model.NewFailedCouponApplicationResult(
			fmt.Sprintf(minimumPurchaseAmountErrorFormat, minimumPurchaseAmount),
			cart.TotalAmount(),
		)
	}
	panic("未実装")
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
