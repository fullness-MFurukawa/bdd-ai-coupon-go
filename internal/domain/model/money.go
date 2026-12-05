package model

import "fmt"

// Money は金額を表す。負の値を許さない。
type Money struct {
	amount int64 // 金額の値（円単位）
}

// NewMoney は金額を生成する。
// amount は金額の値（円単位）を表す。
// 戻り値は生成した金額と、負の値が渡された場合の *DomainError である。
func NewMoney(amount int64) (Money, error) {
	if amount < 0 {
		return Money{}, NewDomainError(fmt.Sprintf("金額に負の値は指定できません: %d", amount))
	}
	return Money{amount: amount}, nil
}

// Amount は金額の値を返す。
// 戻り値は円単位の金額の値である。
func (m Money) Amount() int64 {
	return m.amount
}

// IsLessThan は金額が他の金額より少ないかを判定する。
// other は比較する金額を表す。
// 戻り値はこの金額が other より少ない場合に true である。
func (m Money) IsLessThan(other Money) bool {
	return m.amount < other.amount
}
