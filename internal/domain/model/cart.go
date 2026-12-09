package model

// Cart は買い物かごを表す。ポインタ *Cart で扱う。
// クーポンとポイントは併用できないため、どちらか一方だけを利用した状態をとる。
type Cart struct {
	totalAmount         Money          // 購入金額
	membershipRank      MembershipRank // 会員ランク
	appliedCoupon       *Coupon        // 適用中のクーポン
	discountAmount      Money          // 割引額
	usedPoints          Points         // 利用ポイント
	pointDiscountAmount Money          // ポイントによる値引き額
}

// NewCart は買い物かごを生成する。生成時はクーポンを適用せず、ポイントも利用していない。
// totalAmount は購入金額、membershipRank は会員ランクを表す。
// 戻り値は生成した買い物かごである。
func NewCart(totalAmount Money, membershipRank MembershipRank) *Cart {
	return &Cart{totalAmount: totalAmount, membershipRank: membershipRank}
}

// TotalAmount は購入金額を返す。
// 戻り値は購入金額である。
func (c *Cart) TotalAmount() Money {
	return c.totalAmount
}

// MembershipRank は会員ランクを返す。
// 戻り値は会員ランクである。
func (c *Cart) MembershipRank() MembershipRank {
	return c.membershipRank
}

// AppliedCoupon は適用中のクーポンを返す。
// 戻り値は適用中のクーポンであり、適用していない場合は nil である。
func (c *Cart) AppliedCoupon() *Coupon {
	return c.appliedCoupon
}

// DiscountAmount は割引額を返す。
// 戻り値はクーポンによる割引額である。
func (c *Cart) DiscountAmount() Money {
	return c.discountAmount
}

// UsedPoints は利用ポイントを返す。
// 戻り値は利用ポイントである。
func (c *Cart) UsedPoints() Points {
	return c.usedPoints
}

// PointDiscountAmount はポイントによる値引き額を返す。
// 戻り値はポイントによる値引き額である。
func (c *Cart) PointDiscountAmount() Money {
	return c.pointDiscountAmount
}

// PaymentAmount は支払金額を返す。
// 戻り値は購入金額から割引額とポイントによる値引き額を差し引いた金額である。
func (c *Cart) PaymentAmount() Money {
	// 割引額とポイントによる値引き額は併用されず、いずれも購入金額以下であることを
	// ApplyCoupon と UsePoints で保証しているため、負の値にはならない
	return Money{amount: c.totalAmount.amount - c.discountAmount.amount - c.pointDiscountAmount.amount}
}

// IsCouponApplied はクーポンを適用中かを判定する。
// 戻り値はクーポンを適用中である場合に true である。
func (c *Cart) IsCouponApplied() bool {
	return c.appliedCoupon != nil
}

// IsUsingPoints はポイントを利用中かを判定する。
// 戻り値はポイントを利用中である場合に true である。
func (c *Cart) IsUsingPoints() bool {
	return c.usedPoints.value > 0
}

// ApplyCoupon はクーポンを適用する。クーポンとポイントは併用できないため、ポイントの利用を解除する。
// coupon は適用するクーポン、discountAmount は割引額を表す。
// 戻り値は、割引額が購入金額を超える場合の *DomainError である。
func (c *Cart) ApplyCoupon(coupon *Coupon, discountAmount Money) error {
	if c.totalAmount.IsLessThan(discountAmount) {
		return NewDomainError("割引額が購入金額を超えています")
	}
	c.appliedCoupon = coupon
	c.discountAmount = discountAmount
	c.usedPoints = Points{}
	c.pointDiscountAmount = Money{}
	return nil
}

// CancelCoupon はクーポンを解除する。割引額は 0 円に戻る。
// 戻り値は、クーポンを適用していない場合の *DomainError である。
func (c *Cart) CancelCoupon() error {
	if !c.IsCouponApplied() {
		return NewDomainError("クーポンを適用していないため解除できません")
	}
	c.appliedCoupon = nil
	c.discountAmount = Money{}
	return nil
}

// UsePoints はポイントを利用する。
// points は利用ポイント、pointDiscountAmount はポイントによる値引き額を表す。
// 戻り値は、クーポンを適用中の場合と、ポイントによる値引き額が購入金額を超える場合の *DomainError である。
func (c *Cart) UsePoints(points Points, pointDiscountAmount Money) error {
	if c.IsCouponApplied() {
		return NewDomainError("クーポンを適用中のためポイントを利用できません")
	}
	if c.totalAmount.IsLessThan(pointDiscountAmount) {
		return NewDomainError("ポイントによる値引き額が購入金額を超えています")
	}
	c.usedPoints = points
	c.pointDiscountAmount = pointDiscountAmount
	return nil
}
