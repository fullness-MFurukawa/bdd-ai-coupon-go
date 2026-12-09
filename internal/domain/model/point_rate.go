package model

import "fmt"

// PointRate はポイントの換算率を表す。points ポイントを yen 円として計算する。
type PointRate struct {
	points int64 // ポイントの換算率のポイント数
	yen    int64 // ポイントの換算率の金額
}

// NewPointRate はポイントの換算率を生成する。
// points は換算率のポイント数（1 以上）、yen はそのポイント数に相当する金額（0 以上、円）を表す。
// 戻り値は生成したポイントの換算率と、範囲外の値が渡された場合の *DomainError である。
func NewPointRate(points int64, yen int64) (PointRate, error) {
	if points < 1 {
		return PointRate{}, NewDomainError(fmt.Sprintf("換算率のポイント数は 1 以上で指定してください: %d", points))
	}
	if yen < 0 {
		return PointRate{}, NewDomainError(fmt.Sprintf("換算率の金額に負の値は指定できません: %d", yen))
	}
	return PointRate{points: points, yen: yen}, nil
}

// Points はポイントの換算率のポイント数を返す。
// 戻り値は換算率のポイント数である。
func (r PointRate) Points() int64 {
	return r.points
}

// Yen はポイントの換算率の金額を返す。
// 戻り値は換算率の金額（円）である。
func (r PointRate) Yen() int64 {
	return r.yen
}

// ToMoney はポイントを金額に換算する。1 円未満は切り捨てる。
// points は換算するポイント数を表す。
// 戻り値は換算した金額である。
func (r PointRate) ToMoney(points Points) Money {
	return Money{amount: points.value * r.yen / r.points}
}
