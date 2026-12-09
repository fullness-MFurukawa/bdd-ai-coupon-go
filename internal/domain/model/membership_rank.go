package model

import "fmt"

// MembershipRank は会員ランクを表す。
// 取りうる値は General・Gold・Platinum の3つに限られる。
type MembershipRank struct {
	displayName  string       // 会員ランクの名称
	discountRate DiscountRate // 割引率
}

// General は会員ランクの一般を表す。割引率は 5% である。
var General = MembershipRank{displayName: "一般", discountRate: DiscountRate{percent: 5}}

// Gold は会員ランクのゴールドを表す。割引率は 10% である。
var Gold = MembershipRank{displayName: "ゴールド", discountRate: DiscountRate{percent: 10}}

// Platinum は会員ランクのプラチナを表す。割引率は 15% である。
var Platinum = MembershipRank{displayName: "プラチナ", discountRate: DiscountRate{percent: 15}}

// MembershipRankOf は会員ランクの名称から会員ランクを得る。
// displayName は会員ランクの名称（一般・ゴールド・プラチナ）を表す。
// 戻り値は該当する会員ランクと、該当する会員ランクが無い場合の *DomainError である。
func MembershipRankOf(displayName string) (MembershipRank, error) {
	for _, rank := range []MembershipRank{General, Gold, Platinum} {
		if rank.displayName == displayName {
			return rank, nil
		}
	}
	return MembershipRank{}, NewDomainError(fmt.Sprintf("該当する会員ランクがありません: %q", displayName))
}

// DisplayName は会員ランクの名称を返す。
// 戻り値は会員ランクの名称（一般・ゴールド・プラチナ）である。
func (r MembershipRank) DisplayName() string {
	return r.displayName
}

// DiscountRate は割引率を返す。
// 戻り値は会員ランクに応じた割引率である。
func (r MembershipRank) DiscountRate() DiscountRate {
	return r.discountRate
}
