// Package sliceutil 提供泛型切片操作工具。
// Go 1.18+ 泛型实现，同时使用 samber/lo 简化常见操作。
// 所有函数均为纯函数，不修改原切片。
package sliceutil

import (
	"sort"

	"github.com/samber/lo"
)

// Contains 判断切片是否包含指定元素
func Contains[T comparable](slice []T, item T) bool {
	return lo.Contains(slice, item)
}

// Filter 过滤切片，保留满足条件的元素
func Filter[T any](slice []T, predicate func(T) bool) []T {
	return lo.Filter(slice, func(item T, _ int) bool {
		return predicate(item)
	})
}

// Map 将切片中每个元素映射为另一种类型
func Map[T any, R any](slice []T, iteratee func(T) R) []R {
	return lo.Map(slice, func(item T, _ int) R {
		return iteratee(item)
	})
}

// Reduce 将切片归约为单个值
func Reduce[T any, R any](slice []T, accumulator func(R, T) R, initial R) R {
	return lo.Reduce(slice, func(acc R, item T, _ int) R {
		return accumulator(acc, item)
	}, initial)
}

// Unique 去重（需要 comparable）
func Unique[T comparable](slice []T) []T {
	return lo.Uniq(slice)
}

// Chunk 将切片按指定大小分块
func Chunk[T any](slice []T, size int) [][]T {
	return lo.Chunk(slice, size)
}

// Flatten 将二维切片展平为一维
func Flatten[T any](slices [][]T) []T {
	return lo.Flatten(slices)
}

// GroupBy 按条件分组
func GroupBy[T any, K comparable](slice []T, iteratee func(T) K) map[K][]T {
	return lo.GroupBy(slice, iteratee)
}

// KeyBy 将切片转为 Map，以指定字段为 key
func KeyBy[T any, K comparable](slice []T, iteratee func(T) K) map[K]T {
	return lo.KeyBy(slice, iteratee)
}

// CountBy 按条件计数
func CountBy[T any](slice []T, predicate func(T) bool) int {
	return lo.CountBy(slice, predicate)
}

// Every 判断是否所有元素都满足条件
func Every[T any](slice []T, predicate func(T) bool) bool {
	return lo.EveryBy(slice, predicate)
}

// Some 判断是否有元素满足条件
func Some[T any](slice []T, predicate func(T) bool) bool {
	return lo.ContainsBy(slice, predicate)
}

// FirstN 返回前 N 个元素
func FirstN[T any](slice []T, n int) []T {
	if n >= len(slice) {
		return slice
	}
	return slice[:n]
}

// LastN 返回最后 N 个元素
func LastN[T any](slice []T, n int) []T {
	if n >= len(slice) {
		return slice
	}
	return slice[len(slice)-n:]
}

// Reverse 反转切片（返回新切片）
func Reverse[T any](slice []T) []T {
	result := make([]T, len(slice))
	copy(result, slice)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result
}

// SortBy 按自定义规则排序（返回新切片）
func SortBy[T any](slice []T, less func(a, b T) bool) []T {
	result := make([]T, len(slice))
	copy(result, slice)
	sort.Slice(result, func(i, j int) bool {
		return less(result[i], result[j])
	})
	return result
}

// DistinctBy 按指定字段去重
func DistinctBy[T any, K comparable](slice []T, keyFn func(T) K) []T {
	return lo.UniqBy(slice, keyFn)
}

// Intersection 返回两个切片的交集
func Intersection[T comparable](a, b []T) []T {
	return lo.Intersect(a, b)
}

// Difference 返回 a 中不在 b 中的元素
func Difference[T comparable](a, b []T) []T {
	return lo.Difference(a, b)
}

// ToMap 将切片转为 map[value]struct{} 用于快速查找
func ToMap[T comparable](slice []T) map[T]struct{} {
	m := make(map[T]struct{}, len(slice))
	for _, v := range slice {
		m[v] = struct{}{}
	}
	return m
}

// Shuffle 随机打乱切片（返回新切片，需外部引入 rand）
// 注意：Go 1.20+ 使用 math/rand/v2

// ToAny 将类型切片转为 any 切片
func ToAny[T any](slice []T) []any {
	result := make([]any, len(slice))
	for i, v := range slice {
		result[i] = v
	}
	return result
}
