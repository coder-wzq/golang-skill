// Package maputil 提供 Map 类型的泛型工具函数。
// 包含：遍历、过滤、合并、反转、按值排序等常用操作。
package maputil

import (
	"sort"

	"github.com/samber/lo"
)

// Keys 返回 map 的所有 key
func Keys[K comparable, V any](m map[K]V) []K {
	return lo.Keys(m)
}

// Values 返回 map 的所有 value
func Values[K comparable, V any](m map[K]V) []V {
	return lo.Values(m)
}

// Entries 返回 map 的键值对切片
func Entries[K comparable, V any](m map[K]V) lo.Entry[K, V] {
	return lo.Entries(m)
}

// MapKeys 将 map 的 key 通过函数转换为新类型
func MapKeys[K comparable, V any, R comparable](m map[K]V, iteratee func(K, V) R) map[R]V {
	return lo.Assign(lo.MapToSlice(m, func(k K, v V) lo.Entry[R, V] {
		return lo.Entry[R, V]{Key: iteratee(k, v), Value: v}
	})...)
}

// Filter 过滤 map，保留满足条件的键值对
func Filter[K comparable, V any](m map[K]V, predicate func(K, V) bool) map[K]V {
	return lo.PickBy(m, predicate)
}

// Merge 合并多个 map，后面的覆盖前面的
func Merge[K comparable, V any](maps ...map[K]V) map[K]V {
	return lo.Assign(maps...)
}

// Invert 反转 map（key ↔ value），value 必须 comparable
func Invert[K comparable, V comparable](m map[K]V) map[V]K {
	return lo.Invert(m)
}

// HasAllKeys 判断 map 是否包含所有指定 key
func HasAllKeys[K comparable, V any](m map[K]V, keys ...K) bool {
	return lo.EveryBy(keys, func(key K) bool {
		_, ok := m[key]
		return ok
	})
}

// HasAnyKey 判断 map 是否包含任意一个指定 key
func HasAnyKey[K comparable, V any](m map[K]V, keys ...K) bool {
	return lo.ContainsBy(keys, func(key K) bool {
		_, ok := m[key]
		return ok
	})
}

// Omit 返回移除指定 key 后的新 map
func Omit[K comparable, V any](m map[K]V, keys ...K) map[K]V {
	return lo.OmitByKeys(m, keys)
}

// Pick 只保留指定 key 的键值对
func Pick[K comparable, V any](m map[K]V, keys ...K) map[K]V {
	return lo.PickByKeys(m, keys)
}

// SortedKeys 返回排序后的 key 切片（key 需要 ordered）
func SortedKeys[K comparable, V any](m map[K]V, less func(a, b K) bool) []K {
	keys := lo.Keys(m)
	sort.Slice(keys, func(i, j int) bool {
		return less(keys[i], keys[j])
	})
	return keys
}

// ForEach 遍历 map 并对每个键值对执行操作
func ForEach[K comparable, V any](m map[K]V, fn func(K, V)) {
	for k, v := range m {
		fn(k, v)
	}
}

// ToSlice 将 map 转换为切片，通过函数生成每个元素
func ToSlice[K comparable, V any, R any](m map[K]V, iteratee func(K, V) R) []R {
	return lo.MapToSlice(m, func(k K, v V) R {
		return iteratee(k, v)
	})
}

// CountValues 统计 value 出现次数
func CountValues[K comparable, V comparable](m map[K]V) map[V]int {
	counts := make(map[V]int)
	for _, v := range m {
		counts[v]++
	}
	return counts
}

// DefaultValue 获取值，不存在则返回默认值
func DefaultValue[K comparable, V any](m map[K]V, key K, defaultVal V) V {
	if v, ok := m[key]; ok {
		return v
	}
	return defaultVal
}

// GetOrSet 获取值，不存在则调用函数设置并返回
func GetOrSet[K comparable, V any](m map[K]V, key K, fn func() V) V {
	if v, ok := m[key]; ok {
		return v
	}
	v := fn()
	m[key] = v
	return v
}
