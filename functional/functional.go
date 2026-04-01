// Package functional 提供函数式编程风格的工具函数。
// 使用泛型实现，支持惰性求值（通过闭包）。
// 包含：Map/Filter/Reduce、Compose/Pipe、Curry、Memoize 等。
// 也可直接使用 samber/lo 库，本包展示底层原理。
package functional

import (
	"sync"
)

// ============================
// 1. 管道操作
// ============================

// Map 将切片每个元素通过 fn 转换
func Map[T any, R any](slice []T, fn func(T) R) []R {
	result := make([]R, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Filter 过滤切片
func Filter[T any](slice []T, fn func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce 归约
func Reduce[T any, R any](slice []T, fn func(R, T) R, initial R) R {
	acc := initial
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

// FlatMap 先 Map 再展平
func FlatMap[T any, R any](slice []T, fn func(T) []R) []R {
	var result []R
	for _, v := range slice {
		result = append(result, fn(v)...)
	}
	return result
}

// ForEach 遍历执行
func ForEach[T any](slice []T, fn func(T)) {
	for _, v := range slice {
		fn(v)
	}
}

// ============================
// 2. 函数组合
// ============================

// Compose 从右向左组合函数: Compose(f, g)(x) = f(g(x))
func Compose[T any](fns ...func(T) T) func(T) T {
	return func(x T) T {
		// 从最后一个开始执行
		result := x
		for i := len(fns) - 1; i >= 0; i-- {
			result = fns[i](result)
		}
		return result
	}
}

// Pipe 从左向右组合函数: Pipe(f, g)(x) = g(f(x))
func Pipe[T any](fns ...func(T) T) func(T) T {
	return func(x T) T {
		result := x
		for _, fn := range fns {
			result = fn(result)
		}
		return result
	}
}

// ============================
// 3. 柯里化
// ============================

// Curry2 将二元函数柯里化
func Curry2[A, B, R any](fn func(A, B) R) func(A) func(B) R {
	return func(a A) func(B) R {
		return func(b B) R {
			return fn(a, b)
		}
	}
}

// Curry3 将三元函数柯里化
func Curry3[A, B, C, R any](fn func(A, B, C) R) func(A) func(B) func(C) R {
	return func(a A) func(B) func(C) R {
		return func(b B) func(C) R {
			return func(c C) R {
				return fn(a, b, c)
			}
		}
	}
}

// ============================
// 4. 缓存 (Memoize)
// ============================

// Memoize 缓存函数结果（线程安全）
func Memoize[K comparable, V any](fn func(K) V) func(K) V {
	cache := make(map[K]V)
	var mu sync.RWMutex

	return func(k K) V {
		mu.RLock()
		if v, ok := cache[k]; ok {
			mu.RUnlock()
			return v
		}
		mu.RUnlock()

		mu.Lock()
		defer mu.Unlock()
		// Double check
		if v, ok := cache[k]; ok {
			return v
		}
		v := fn(k)
		cache[k] = v
		return v
	}
}

// ============================
// 5. 惰性求值
// ============================

// Lazy 惰性求值，延迟到第一次调用时执行
func Lazy[T any](fn func() T) func() T {
	var once sync.Once
	var result T
	return func() T {
		once.Do(func() {
			result = fn()
		})
		return result
	}
}

// ============================
// 6. Maybe / Either
// ============================

// Maybe 表示可能为空的值
type Maybe[T any] struct {
	value  T
	hasVal bool
}

// Some 创建有值的 Maybe
func Some[T any](v T) Maybe[T] {
	return Maybe[T]{value: v, hasVal: true}
}

// None 创建空的 Maybe
func None[T any]() Maybe[T] {
	return Maybe[T]{hasVal: false}
}

// IsSome 是否有值
func (m Maybe[T]) IsSome() bool {
	return m.hasVal
}

// IsNone 是否为空
func (m Maybe[T]) IsNone() bool {
	return !m.hasVal
}

// Get 获取值（无值时 panic）
func (m Maybe[T]) Get() T {
	if !m.hasVal {
		panic("Maybe has no value")
	}
	return m.value
}

// GetOrElse 获取值，无值时返回默认
func (m Maybe[T]) GetOrElse(defaultVal T) T {
	if m.hasVal {
		return m.value
	}
	return defaultVal
}

// MapMaybe 对 Maybe 的值进行转换
func MapMaybe[T any, R any](m Maybe[T], fn func(T) R) Maybe[R] {
	if m.IsNone() {
		return None[R]()
	}
	return Some(fn(m.value))
}

// Either 表示两种可能的值（Left 错误，Right 正确）
type Either[L, R any] struct {
	left    L
	right   R
	isRight bool
}

// Left 创建左值（通常表示错误）
func Left[L, R any](l L) Either[L, R] {
	return Either[L, R]{left: l, isRight: false}
}

// Right 创建右值（通常表示成功）
func Right[L, R any](r R) Either[L, R] {
	return Either[L, R]{right: r, isRight: true}
}

// IsRight 是否是右值
func (e Either[L, R]) IsRight() bool {
	return e.isRight
}

// IsLeft 是否是左值
func (e Either[L, R]) IsLeft() bool {
	return !e.isRight
}

// GetRight 获取右值（左值时 panic）
func (e Either[L, R]) GetRight() R {
	if !e.isRight {
		panic("Either is Left")
	}
	return e.right
}

// GetLeft 获取左值（右值时 panic）
func (e Either[L, R]) GetLeft() L {
	if e.isRight {
		panic("Either is Right")
	}
	return e.left
}

// ============================
// 7. 条件选择
// ============================

// Ternary 三元运算符替代
func Ternary[T any](cond bool, trueVal, falseVal T) T {
	if cond {
		return trueVal
	}
	return falseVal
}

// Coalesce 返回第一个非零值
func Coalesce[T comparable](vals ...T) T {
	var zero T
	for _, v := range vals {
		if v != zero {
			return v
		}
	}
	return zero
}
