// Package intutil 提供数值类型常用工具函数。
// 包含：范围限制、绝对值、最大最小、数字验证等。
// Go 1.18+ 泛型实现，支持所有有序数值类型。
package intutil

import (
	"cmp"
)

// Numeric 约束：所有数值类型
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Clamp 将值限制在 [min, max] 范围内
func Clamp[T cmp.Ordered](v, min, max T) T {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// Min 返回两个值中的较小者
func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// Max 返回两个值中的较大者
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Abs 返回绝对值（整数版）
func Abs[T cmp.Ordered](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

// Between 判断值是否在 [min, max] 范围内
func Between[T cmp.Ordered](v, min, max T) bool {
	return v >= min && v <= max
}

// Sum 计算切片中所有元素的和
func Sum[T Numeric](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

// Avg 计算平均值
func Avg[T Numeric](nums []T) float64 {
	if len(nums) == 0 {
		return 0
	}
	return float64(Sum(nums)) / float64(len(nums))
}

// Percent 计算百分比 (部分/整体 * 100)
func Percent[T Numeric](part, total T) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}

// IsEven 判断是否为偶数
func IsEven[T cmp.Ordered](n T) bool {
	return n%2 == 0
}

// IsOdd 判断是否为奇数
func IsOdd[T cmp.Ordered](n T) bool {
	return n%2 != 0
}

// Pow 整数幂运算
func Pow[T cmp.Ordered](base, exp T) T {
	result := T(1)
	for exp > 0 {
		if exp%2 == 1 {
			result *= base
		}
		base *= base
		exp /= 2
	}
	return result
}

// GCD 最大公约数
func GCD[T cmp.Ordered](a, b T) T {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM 最小公倍数
func LCM[T cmp.Ordered](a, b T) T {
	return a / GCD(a, b) * b
}

// InRange 判断索引是否在切片范围内
func InRange(index, length int) bool {
	return index >= 0 && index < length
}
