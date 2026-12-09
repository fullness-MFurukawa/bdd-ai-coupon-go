package model

import "fmt"

// DiscountRate は割引率を表す。パーセント単位で、0〜100 の値をとる。
type DiscountRate struct {
	percent int64 // 割引率の値
}

// NewDiscountRate は割引率を生成する。
// percent はパーセント単位の割引率の値を表す。
// 戻り値は生成した割引率と、0〜100 以外の値が渡された場合の *DomainError である。
func NewDiscountRate(percent int64) (DiscountRate, error) {
	if percent < 0 || percent > 100 {
		return DiscountRate{}, NewDomainError(fmt.Sprintf("割引率は 0〜100 で指定してください: %d", percent))
	}
	return DiscountRate{percent: percent}, nil
}

// Percent は割引率の値を返す。
// 戻り値はパーセント単位の割引率の値である。
func (r DiscountRate) Percent() int64 {
	return r.percent
}

// ApplyTo は割引率を適用する。割引額の端数は切り捨てるため、1 円未満を切り捨てる。
// amount は割引率を適用する金額を表す。
// 戻り値は amount に割引率を掛けて 1 円未満を切り捨てた金額である。
func (r DiscountRate) ApplyTo(amount Money) Money {
	return Money{amount: amount.amount * r.percent / 100}
}
