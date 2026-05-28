package limina

import "fmt"

// AbortError はリクエストを中断するエラー。
// Middleware 内で Abort() を返すとチェーンの残りをスキップし、クライアントにエラーレスポンスを返す。
type AbortError struct {
	StatusCode int
	Message    string
}

func (e *AbortError) Error() string {
	return fmt.Sprintf("%d: %s", e.StatusCode, e.Message)
}

func Abort(statusCode int, message string) error {
	return &AbortError{StatusCode: statusCode, Message: message}
}
