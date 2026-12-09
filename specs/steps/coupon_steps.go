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
	pointRate             model.PointRate                     // ポイントの換算率
	now                   time.Time                           // 現在日時
	membershipRank        model.MembershipRank                // 会員ランク
	totalAmount           model.Money                         // 購入金額
	result                model.CouponApplicationResult       // 適用結果
	coupon                *model.Coupon                       // クーポン
	cart                  *model.Cart                         // 買い物かご
	pointUsageResult      model.PointUsageResult              // ポイントの利用結果
	errorMessage          string                              // 表示されたエラーメッセージ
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
	ctx.Given(`^ポイントを (\d+) ポイント利用する$`, s.UsePoints)
	ctx.Given(`^ポイントによる値引き額は (\d+) 円である$`, s.PointDiscountAmountIs)
	ctx.Given(`^支払金額は (\d+) 円である$`, s.PaymentAmountIs)
	ctx.Given(`^クーポン "([^"]*)" を適用済みである$`, s.CouponIsApplied)

	ctx.When(`^クーポン "([^"]*)" を適用する$`, s.ApplyCoupon)
	ctx.When(`^クーポン "([^"]*)" を解除する$`, s.CancelCoupon)
	ctx.When(`^ポイントを (\d+) ポイント利用する$`, s.UsePoints)

	ctx.Then(`^クーポンの適用は失敗する$`, s.CouponApplicationFails)
	ctx.Then(`^クーポンの適用は成功する$`, s.CouponApplicationSucceeds)
	ctx.Then(`^エラーメッセージ "([^"]*)" が表示される$`, s.ErrorMessageIsShown)
	ctx.Then(`^割引額は (\d+) 円である$`, s.DiscountAmountIs)
	ctx.Then(`^支払金額は (\d+) 円である$`, s.PaymentAmountIs)
	ctx.Then(`^適用された割引率は (\d+) パーセントである$`, s.AppliedDiscountRateIs)
	ctx.Then(`^割引上限が適用される$`, s.MaximumDiscountIsApplied)
	ctx.Then(`^ポイントの利用は解除される$`, s.PointUsageIsCancelled)
	ctx.Then(`^利用ポイントは (\d+) ポイントである$`, s.UsedPointsIs)
	ctx.Then(`^ポイントによる値引き額は (\d+) 円である$`, s.PointDiscountAmountIs)
	ctx.Then(`^ポイントの利用は失敗する$`, s.PointUsageFails)
	ctx.Then(`^ポイントの利用は成功する$`, s.PointUsageSucceeds)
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
	rate, err := model.NewPointRate(int64(points), int64(yen))
	if err != nil {
		return err
	}
	s.pointRate = rate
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
	result, err := s.service.Apply(s.prepareCoupon(), s.prepareCart(), s.now)
	if err != nil {
		return err
	}
	s.result = result
	s.errorMessage = result.ErrorMessage()
	return nil
}

// CouponIsApplied は、クーポンを適用済みの状況を準備する。
// couponCode は適用済みのクーポンの券種コードを表す。
// 戻り値は準備に失敗した場合のエラーであり、クーポンを適用できなかった場合も含む。
func (s *CouponSteps) CouponIsApplied(couponCode string) error {
	if err := s.ApplyCoupon(couponCode); err != nil {
		return err
	}
	if !s.result.Successful() {
		return fmt.Errorf("クーポンを適用済みの状況を準備できません: %q", s.result.ErrorMessage())
	}
	return nil
}

// CancelCoupon は、クーポンを解除する。
// couponCode は解除するクーポンの券種コードを表す。
// 戻り値は操作に失敗した場合のエラーである。
func (s *CouponSteps) CancelCoupon(couponCode string) error {
	return s.service.Cancel(s.prepareCart())
}

// UsePoints は、ポイントを利用する。前提とならばの両方で用いる。
// points は利用するポイント数を表す。
// 戻り値は操作に失敗した場合のエラーである。
func (s *CouponSteps) UsePoints(points int) error {
	usedPoints, err := model.NewPoints(int64(points))
	if err != nil {
		return err
	}
	result, err := s.service.UsePoints(s.prepareCart(), usedPoints, s.pointRate)
	if err != nil {
		return err
	}
	s.pointUsageResult = result
	s.errorMessage = result.ErrorMessage()
	return nil
}

// prepareCoupon は、背景で保持した値からクーポンを生成する。生成済みの場合はそのクーポンを返す。
// 戻り値はクーポンである。
func (s *CouponSteps) prepareCoupon() *model.Coupon {
	if s.coupon == nil {
		s.coupon = model.NewCoupon(s.couponCode, s.minimumPurchaseAmount, s.maximumDiscountAmount, s.expirationDate)
	}
	return s.coupon
}

// prepareCart は、前提で保持した値から買い物かごを生成する。生成済みの場合はその買い物かごを返す。
// 戻り値は買い物かごである。
func (s *CouponSteps) prepareCart() *model.Cart {
	if s.cart == nil {
		s.cart = model.NewCart(s.totalAmount, s.membershipRank)
	}
	return s.cart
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
	if s.errorMessage != errorMessage {
		return fmt.Errorf("エラーメッセージ: 期待した値 %q、実際の値 %q", errorMessage, s.errorMessage)
	}
	return nil
}

// DiscountAmountIs は、割引額を検証する。
// discountAmount は期待する割引額（円）を表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) DiscountAmountIs(discountAmount int) error {
	actual := s.prepareCart().DiscountAmount().Amount()
	if actual != int64(discountAmount) {
		return fmt.Errorf("割引額: 期待した値 %d 円、実際の値 %d 円", discountAmount, actual)
	}
	return nil
}

// PaymentAmountIs は、支払金額を検証する。前提とならばの両方で用いる。
// paymentAmount は期待する支払金額（円）を表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) PaymentAmountIs(paymentAmount int) error {
	actual := s.prepareCart().PaymentAmount().Amount()
	if actual != int64(paymentAmount) {
		return fmt.Errorf("支払金額: 期待した値 %d 円、実際の値 %d 円", paymentAmount, actual)
	}
	return nil
}

// CouponApplicationSucceeds は、クーポンの適用が成功したことを検証する。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) CouponApplicationSucceeds() error {
	if !s.result.Successful() {
		return fmt.Errorf("適用結果の成否: 期待した値 %t、実際の値 %t（エラーメッセージ %q）",
			true, s.result.Successful(), s.result.ErrorMessage())
	}
	return nil
}

// AppliedDiscountRateIs は、適用された割引率を検証する。
// appliedDiscountRate は期待する割引率（パーセント）を表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) AppliedDiscountRateIs(appliedDiscountRate int) error {
	actual := s.result.AppliedDiscountRate().Percent()
	if actual != int64(appliedDiscountRate) {
		return fmt.Errorf("適用された割引率: 期待した値 %d パーセント、実際の値 %d パーセント", appliedDiscountRate, actual)
	}
	return nil
}

// MaximumDiscountIsApplied は、割引上限が適用されたことを検証する。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) MaximumDiscountIsApplied() error {
	if !s.result.MaximumDiscountApplied() {
		return fmt.Errorf("割引上限が適用されたか: 期待した値 %t、実際の値 %t", true, s.result.MaximumDiscountApplied())
	}
	return nil
}

// PointUsageIsCancelled は、ポイントの利用が解除されたことを検証する。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) PointUsageIsCancelled() error {
	if !s.result.PointUsageCancelled() {
		return fmt.Errorf("ポイントの利用が解除されたか: 期待した値 %t、実際の値 %t", true, s.result.PointUsageCancelled())
	}
	return nil
}

// UsedPointsIs は、利用ポイントを検証する。
// usedPoints は期待する利用ポイントを表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) UsedPointsIs(usedPoints int) error {
	actual := s.prepareCart().UsedPoints().Value()
	if actual != int64(usedPoints) {
		return fmt.Errorf("利用ポイント: 期待した値 %d ポイント、実際の値 %d ポイント", usedPoints, actual)
	}
	return nil
}

// PointDiscountAmountIs は、ポイントによる値引き額を検証する。前提とならばの両方で用いる。
// pointDiscountAmount は期待するポイントによる値引き額（円）を表す。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) PointDiscountAmountIs(pointDiscountAmount int) error {
	actual := s.prepareCart().PointDiscountAmount().Amount()
	if actual != int64(pointDiscountAmount) {
		return fmt.Errorf("ポイントによる値引き額: 期待した値 %d 円、実際の値 %d 円", pointDiscountAmount, actual)
	}
	return nil
}

// PointUsageFails は、ポイントの利用が失敗したことを検証する。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) PointUsageFails() error {
	if s.pointUsageResult.Successful() {
		return fmt.Errorf("ポイントの利用結果の成否: 期待した値 %t、実際の値 %t", false, s.pointUsageResult.Successful())
	}
	return nil
}

// PointUsageSucceeds は、ポイントの利用が成功したことを検証する。
// 戻り値は検証に失敗した場合の、期待した値と実際の値を含むエラーである。
func (s *CouponSteps) PointUsageSucceeds() error {
	if !s.pointUsageResult.Successful() {
		return fmt.Errorf("ポイントの利用結果の成否: 期待した値 %t、実際の値 %t（エラーメッセージ %q）",
			true, s.pointUsageResult.Successful(), s.pointUsageResult.ErrorMessage())
	}
	return nil
}
