// Package errhandling 提供 Go 错误处理最佳实践。
// 包含：
//   1. 自定义错误类型（业务错误、可重试错误）
//   2. 错误包装与解包（errors.Is / errors.As）
//   3. Sentinel 错误
//   4. 错误码体系
//   5. 错误链可视化
//
// 纯标准库实现，无第三方依赖。
package errhandling

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

// ============================
// 1. Sentinel Errors — 预定义错误
// ============================

var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("resource conflict")
	ErrTimeout      = errors.New("request timeout")
	ErrInternal     = errors.New("internal error")
)

// ============================
// 2. BusinessError — 业务错误
// ============================

// BusinessError 业务层错误，包含错误码和可选的原始错误
type BusinessError struct {
	Code    int    // 业务错误码
	Message string // 用户友好的错误信息
	err     error  // 原始错误（不暴露给用户）
}

func (e *BusinessError) Error() string {
	if e.err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *BusinessError) Unwrap() error {
	return e.err
}

// NewBusinessError 创建业务错误
func NewBusinessError(code int, message string, err error) *BusinessError {
	return &BusinessError{Code: code, Message: message, err: err}
}

// ============================
// 3. RetryableError — 可重试错误
// ============================

// RetryableError 标记可重试的错误
type RetryableError struct {
	err       error
	maxRetry  int
}

func (e *RetryableError) Error() string {
	return fmt.Sprintf("retryable (max %d): %v", e.maxRetry, e.err)
}

func (e *RetryableError) Unwrap() error {
	return e.err
}

func (e *RetryableError) MaxRetry() int {
	return e.maxRetry
}

// IsRetryable 判断错误是否可重试
func IsRetryable(err error) bool {
	var re *RetryableError
	return errors.As(err, &re)
}

// NewRetryableError 创建可重试错误
func NewRetryableError(err error, maxRetry int) *RetryableError {
	return &RetryableError{err: err, maxRetry: maxRetry}
}

// ============================
// 4. MultiError — 多错误聚合
// ============================

// MultiError 聚合多个错误
type MultiError struct {
	errs []error
}

func (me *MultiError) Error() string {
	msgs := make([]string, len(me.errs))
	for i, err := range me.errs {
		msgs[i] = err.Error()
	}
	return fmt.Sprintf("[%d errors: %s]", len(me.errs), strings.Join(msgs, "; "))
}

func (me *MultiError) Errors() []error {
	return me.errs
}

func (me *MultiError) Len() int {
	return len(me.errs)
}

// Add 添加错误（nil 自动忽略）
func (me *MultiError) Add(err error) {
	if err != nil {
		me.errs = append(me.errs, err)
	}
}

// Err 如果有错误则返回 MultiError，否则返回 nil
func (me *MultiError) Err() error {
	if len(me.errs) == 0 {
		return nil
	}
	return me
}

// ============================
// 5. WithStack — 带调用栈的错误
// ============================

// StackError 携带调用栈信息的错误
type StackError struct {
	err   error
	stack string
}

func (e *StackError) Error() string {
	return fmt.Sprintf("%s\n%s", e.err.Error(), e.stack)
}

func (e *StackError) Unwrap() error {
	return e.err
}

func (e *StackError) Stack() string {
	return e.stack
}

// WithStack 给错误附加调用栈
func WithStack(err error) error {
	if err == nil {
		return nil
	}
	// 如果已经有栈信息，不再重复
	var se *StackError
	if errors.As(err, &se) {
		return err
	}

	var buf strings.Builder
	for i := 2; i < 10; i++ {
		_, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		fmt.Fprintf(&buf, "\t%s:%d\n", file, line)
	}
	return &StackError{err: err, stack: buf.String()}
}

// ============================
// 6. Error Recovery — 安全恢复
// ============================

// SafeGo 安全启动 goroutine，panic 不会导致程序崩溃
func SafeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				// 生产环境应记录日志或上报
				fmt.Printf("[PANIC RECOVERED] %v\n", r)
			}
		}()
		fn()
	}()
}

// SafeCall 安全调用函数，捕获 panic 作为 error 返回
func SafeCall(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = fmt.Errorf("panic: %w", e)
			} else {
				err = fmt.Errorf("panic: %v", r)
			}
		}
	}()
	return fn()
}

// ============================
// 7. 工具函数
// ============================

// Is 判断错误链中是否包含目标错误
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As 将错误转换为目标类型
func As[T error](err error) (T, bool) {
	var target T
	ok := errors.As(err, &target)
	return target, ok
}

// RootCause 获取错误链的根因
func RootCause(err error) error {
	for {
		unwrapped := errors.Unwrap(err)
		if unwrapped == nil {
			return err
		}
		err = unwrapped
	}
}
