package steps

import (
	"fmt"
	"time"

	"github.com/cucumber/godog"

	"github.com/fullness-MFurukawa/bdd-ai-coupon-go/internal/domain/model"
	"github.com/fullness-MFurukawa/bdd-ai-coupon-go/internal/domain/service"
)

// dateLayout は .feature に記述された日付の書式を表す。
const dateLayout = "2006-01-02"

// dateTimeLayout は .feature に記述された日時の書式を表す。
const dateTimeLayout = "2006-01-02 15:04:05"

// CouponSteps はクーポンによる割引の適用のステップ定義を表す。
type CouponSteps struct {
	couponCode            model.CouponCode                    // 券種コード
	minimumPurchaseAmount model.Money                         // 最低購入金額
	maximumDiscountAmount model.Money                         // 割引上限額
	expirationDate        model.ExpirationDate                // 有効期限
	pointRatePoints       int                                 // ポイントの換算率のポイント数
	pointRateYen          int                                 // ポイントの換算率の金額
	now                   time.Time                           // 現在日時
	membershipRank        model.MembershipRank                // 会員ランク
	totalAmount           model.Money                         // 購入金額
	result                model.CouponApplicationResult       // 適用結果
	service               *service.DiscountCalculationService // 割引計算
}

// InitializeScenario は、ステップ定義を godog に登録する。
// ctx はシナリオごとに godog から渡される登録先を表す。
func InitializeScenario(ctx *godog.ScenarioContext) {
	s := &CouponSteps{service: service.NewDiscountCalculationService()}

	ctx.Given(`^クーポン "([^"]*)" が存在する$`, s.CouponExists)
	ctx.Given(`^クーポン "([^"]*)" の最低購入金額は (\d+) 円である$`, s.CouponHasMinimumPurchaseAmount)
	ctx.Given(`^クーポン "([^"]*)" の割引上限額は (\d+) 円である$`, s.CouponHasMaximumDiscountAmount)
	ctx.Given(`^クーポン "([^"]*)" の有効期限は "([^"]*)" である$`, s.CouponExpiresOn)
	ctx.Given(`^割引額の端数は切り捨てる$`, s.DiscountFractionIsTruncated)
	ctx.Given(`^ポイントは (\d+) ポイントを (\d+) 円として計算する$`, s.PointRateIs)
	ctx.Given(`^現在日時は "([^"]*)" である$`, s.CurrentDateTimeIs)
	ctx.Given(`^ポイントを利用しない$`, s.PointsAreNotUsed)
	ctx.Given(`^会員ランクは "([^"]*)" である$`, s.MembershipRankIs)
	ctx.Given(`^カートの購入金額は (\d+) 円である$`, s.CartTotalAmountIs)

	ctx.When(`^クーポン "([^"]*)" を適用する$`, s.ApplyCoupon)

	ctx.Then(`^クーポンの適用は失敗する$`, s.CouponApplicationFails)
	ctx.Then(`^エラーメッセージ "([^"]*)" が表示される$`, s.ErrorMessageIsShown)
	ctx.Then(`^割引額は (\d+) 円である$`, s.DiscountAmountIs)
	ctx.Then(`^支払金額は (\d+) 円である$`, s.PaymentAmountIs)
}

// CouponExists は、クーポンが存在する状況を準備する。
// couponCode は券種コードを表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) CouponExists(couponCode string) error {
	code, err := model.NewCouponCode(couponCode)
	if err != nil {
		return err
	}
	s.couponCode = code
	return nil
}

// CouponHasMinimumPurchaseAmount は、クーポンの最低購入金額を準備する。
// couponCode は券種コード、minimumPurchaseAmount は最低購入金額（円）を表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) CouponHasMinimumPurchaseAmount(couponCode string, minimumPurchaseAmount int) error {
	amount, err := model.NewMoney(int64(minimumPurchaseAmount))
	if err != nil {
		return err
	}
	s.minimumPurchaseAmount = amount
	return nil
}

// CouponHasMaximumDiscountAmount は、クーポンの割引上限額を準備する。
// couponCode は券種コード、maximumDiscountAmount は割引上限額（円）を表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) CouponHasMaximumDiscountAmount(couponCode string, maximumDiscountAmount int) error {
	amount, err := model.NewMoney(int64(maximumDiscountAmount))
	if err != nil {
		return err
	}
	s.maximumDiscountAmount = amount
	return nil
}

// CouponExpiresOn は、クーポンの有効期限を準備する。
// couponCode は券種コード、expirationDate は有効期限の日付の文字列を表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) CouponExpiresOn(couponCode string, expirationDate string) error {
	date, err := time.Parse(dateLayout, expirationDate)
	if err != nil {
		return err
	}
	s.expirationDate = model.NewExpirationDate(date)
	return nil
}

// DiscountFractionIsTruncated は、割引額の端数を切り捨てる状況を準備する。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) DiscountFractionIsTruncated() error {
	return nil
}

// PointRateIs は、ポイントの換算率を準備する。
// points はポイント数、yen はそのポイント数に相当する金額（円）を表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) PointRateIs(points int, yen int) error {
	s.pointRatePoints = points
	s.pointRateYen = yen
	return nil
}

// CurrentDateTimeIs は、現在日時を準備する。
// now は現在日時の文字列を表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) CurrentDateTimeIs(now string) error {
	parsed, err := time.Parse(dateTimeLayout, now)
	if err != nil {
		return err
	}
	s.now = parsed
	return nil
}

// PointsAreNotUsed は、ポイントを利用しない状況を準備する。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) PointsAreNotUsed() error {
	return nil
}

// MembershipRankIs は、会員ランクを準備する。
// membershipRank は会員ランクの名称を表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) MembershipRankIs(membershipRank string) error {
	rank, err := model.MembershipRankOf(membershipRank)
	if err != nil {
		return err
	}
	s.membershipRank = rank
	return nil
}

// CartTotalAmountIs は、買い物かごの購入金額を準備する。
// totalAmount は購入金額（円）を表す。
// 戻り値は準備に失敗した場合のエラーである。
func (s *CouponSteps) CartTotalAmountIs(totalAmount int) error {
	amount, err := model.NewMoney(int64(totalAmount))
	if err != nil {
		return err
	}
	s.totalAmount = amount
	return nil
}

// ApplyCoupon は、クーポンを適用する。
// couponCode は適用するクーポンの券種コードを表す。
// 戻り値は操作に失敗した場合のエラーである。
func (s *CouponSteps) ApplyCoupon(couponCode string) error {
	coupon := model.NewCoupon(s.couponCode, s.minimumPurchaseAmount, s.maximumDiscountAmount, s.expirationDate)
	cart := model.NewCart(s.totalAmount, s.membershipRank)
	s.result = s.service.Apply(coupon, cart, s.now)
	return nil
}

// CouponApplicationFails は、クーポンの適用が失敗したことを検証する。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) CouponApplicationFails() error {
	if s.result.Successful() {
		return fmt.Errorf("適用結果の成否: 期待した値 %t、実際の値 %t", false, s.result.Successful())
	}
	return nil
}

// ErrorMessageIsShown は、エラーメッセージが表示されることを検証する。
// errorMessage は期待するエラーメッセージを表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) ErrorMessageIsShown(errorMessage string) error {
	if s.result.ErrorMessage() != errorMessage {
		return fmt.Errorf("エラーメッセージ: 期待した値 %q、実際の値 %q", errorMessage, s.result.ErrorMessage())
	}
	return nil
}

// DiscountAmountIs は、割引額を検証する。
// discountAmount は期待する割引額（円）を表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) DiscountAmountIs(discountAmount int) error {
	if s.result.DiscountAmount().Amount() != int64(discountAmount) {
		return fmt.Errorf("割引額: 期待した値 %d 円、実際の値 %d 円", discountAmount, s.result.DiscountAmount().Amount())
	}
	return nil
}

// PaymentAmountIs は、支払金額を検証する。
// paymentAmount は期待する支払金額（円）を表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) PaymentAmountIs(paymentAmount int) error {
	if s.result.PaymentAmount().Amount() != int64(paymentAmount) {
		return fmt.Errorf("支払金額: 期待した値 %d 円、実際の値 %d 円", paymentAmount, s.result.PaymentAmount().Amount())
	}
	return nil
}
