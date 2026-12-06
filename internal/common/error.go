package common

import "fmt"

// NewErrorf 创建格式化的错误信息。
// 不含时间戳/调用方，保持 error 值可比较。
func NewErrorf(format string, a ...any) error {
	return fmt.Errorf(format, a...)
}

// NewError 创建拼接式错误信息。
func NewError(a ...any) error {
	return fmt.Errorf("%s", fmt.Sprint(a...))
}
