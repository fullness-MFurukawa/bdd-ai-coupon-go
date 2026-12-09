package model

import "fmt"

// Points はポイント数を表す。負の値を許さない。
type Points struct {
	value int64 // ポイント数の値
}

// NewPoints はポイント数を生成する。
// value はポイント数の値を表す。
// 戻り値は生成したポイント数と、負の値が渡された場合の *DomainError である。
func NewPoints(value int64) (Points, error) {
	if value < 0 {
		return Points{}, NewDomainError(fmt.Sprintf("ポイント数に負の値は指定できません: %d", value))
	}
	return Points{value: value}, nil
}

// Value はポイント数の値を返す。
// 戻り値はポイント数の値である。
func (p Points) Value() int64 {
	return p.value
}
