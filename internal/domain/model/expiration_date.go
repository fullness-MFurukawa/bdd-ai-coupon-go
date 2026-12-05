package model

import "time"

// ExpirationDate は有効期限を表す。当日まで有効とする。
type ExpirationDate struct {
	date time.Time // 有効期限の日付（時刻は 0 時、タイムゾーンは time.UTC）
}

// NewExpirationDate は有効期限を生成する。
// date は有効期限の日付を表す。
// 戻り値は生成した有効期限である。
func NewExpirationDate(date time.Time) ExpirationDate {
	year, month, day := date.Date()
	return ExpirationDate{date: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// Date は有効期限の日付を返す。
// 戻り値は有効期限の日付（時刻は 0 時、タイムゾーンは time.UTC）である。
func (e ExpirationDate) Date() time.Time {
	return e.date
}

// IsValidOn は指定した日が有効期限内かを判定する。当日まで有効とし、時刻は無視する。
// date は判定する日付を表す。
// 戻り値は date の日付が有効期限の日付以前である場合に true である。
func (e ExpirationDate) IsValidOn(date time.Time) bool {
	year, month, day := date.Date()
	return !time.Date(year, month, day, 0, 0, 0, 0, time.UTC).After(e.date)
}
