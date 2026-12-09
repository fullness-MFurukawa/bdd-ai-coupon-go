package model

// PointUsageResult はポイントの利用結果を表す。
// ポイントを利用できないことは業務上の正常な結果であるため、エラーではなくこの型で返す。
type PointUsageResult struct {
	successful   bool   // 成否
	errorMessage string // エラーメッセージ
}

// NewSuccessfulPointUsageResult は成功したポイントの利用結果を生成する。
// 戻り値は成功したポイントの利用結果であり、エラーメッセージは空文字列となる。
func NewSuccessfulPointUsageResult() PointUsageResult {
	return PointUsageResult{successful: true, errorMessage: ""}
}

// NewFailedPointUsageResult は失敗したポイントの利用結果を生成する。
// errorMessage はエラーメッセージを表す。
// 戻り値は失敗したポイントの利用結果である。
func NewFailedPointUsageResult(errorMessage string) PointUsageResult {
	return PointUsageResult{successful: false, errorMessage: errorMessage}
}

// Successful は成否を返す。
// 戻り値はポイントの利用に成功した場合に true である。
func (r PointUsageResult) Successful() bool {
	return r.successful
}

// ErrorMessage はエラーメッセージを返す。
// 戻り値はエラーメッセージであり、成功時は空文字列である。
func (r PointUsageResult) ErrorMessage() string {
	return r.errorMessage
}
