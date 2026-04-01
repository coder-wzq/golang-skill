package errhandling

import (
	"errors"
	"fmt"
	"testing"
)

// ============================
// BusinessError Tests
// ============================

func TestBusinessError(t *testing.T) {
	original := errors.New("db connection failed")
	bizErr := NewBusinessError(1001, "数据库错误", original)

	if bizErr.Code != 1001 {
		t.Errorf("code = %d, want 1001", bizErr.Code)
	}

	// 测试 Unwrap
	if !errors.Is(bizErr, original) {
		t.Error("should unwrap to original error")
	}
}

// ============================
// Sentinel Error Tests
// ============================

func TestSentinelErrors(t *testing.T) {
	err := fmt.Errorf("user lookup failed: %w", ErrNotFound)
	if !errors.Is(err, ErrNotFound) {
		t.Error("should be ErrNotFound")
	}
}

// ============================
// RetryableError Tests
// ============================

func TestRetryableError(t *testing.T) {
	original := errors.New("connection refused")
	retryErr := NewRetryableError(original, 3)

	if !IsRetryable(retryErr) {
		t.Error("should be retryable")
	}

	if retryErr.MaxRetry() != 3 {
		t.Errorf("maxRetry = %d, want 3", retryErr.MaxRetry())
	}

	// 普通错误不可重试
	if IsRetryable(original) {
		t.Error("plain error should not be retryable")
	}
}

// ============================
// MultiError Tests
// ============================

func TestMultiError(t *testing.T) {
	me := &MultiError{}
	me.Add(nil) // 应忽略
	me.Add(errors.New("err1"))
	me.Add(errors.New("err2"))

	if me.Len() != 2 {
		t.Errorf("len = %d, want 2", me.Len())
	}

	if me.Err() == nil {
		t.Error("should have error")
	}

	// 空的 MultiError 返回 nil
	empty := &MultiError{}
	if empty.Err() != nil {
		t.Error("empty MultiError should be nil")
	}
}

// ============================
// WithStack Tests
// ============================

func TestWithStack(t *testing.T) {
	err := errors.New("something wrong")
	stackErr := WithStack(err)

	var se *StackError
	if !errors.As(stackErr, &se) {
		t.Error("should be StackError")
	}

	if se.Stack() == "" {
		t.Error("stack should not be empty")
	}

	// 应该能 unwrap 回原始错误
	if !errors.Is(stackErr, err) {
		t.Error("should unwrap to original")
	}

	// nil 不应该包装
	if WithStack(nil) != nil {
		t.Error("WithStack(nil) should be nil")
	}
}

// ============================
// SafeCall Tests
// ============================

func TestSafeCall(t *testing.T) {
	// 正常调用
	err := SafeCall(func() error {
		return nil
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// panic 恢复
	err = SafeCall(func() error {
		panic("test panic")
	})
	if err == nil {
		t.Error("should capture panic as error")
	}
	t.Logf("panic error: %v", err)
}

// ============================
// RootCause Tests
// ============================

func TestRootCause(t *testing.T) {
	root := errors.New("root cause")
	wrapped := fmt.Errorf("context: %w", fmt.Errorf("middle: %w", root))

	got := RootCause(wrapped)
	if got != root {
		t.Errorf("RootCause() = %v, want %v", got, root)
	}
}
