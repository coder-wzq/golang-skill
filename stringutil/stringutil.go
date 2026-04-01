// Package stringutil 提供字符串常用操作技巧。
// 包含：判断、转换、拼接、截取、模板等高频场景。
// 所有函数均为无依赖的纯函数实现，可直接拷贝到项目中使用。
package stringutil

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// IsEmpty 判断字符串是否为空（含纯空白字符）
func IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// IsBlank 判断字符串是否为 nil 或空（用于 *string）
func IsBlank(s *string) bool {
	return s == nil || strings.TrimSpace(*s) == ""
}

// DefaultIfEmpty 如果字符串为空则返回默认值
func DefaultIfEmpty(s, defaultVal string) string {
	if strings.TrimSpace(s) == "" {
		return defaultVal
	}
	return s
}

// ToSnakeCase 驼峰转蛇形：userName → user_name
// 使用 unicode 判断更准确，比正则性能更好
func ToSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				result.WriteRune('_')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// ToCamelCase 蛇形转驼峰：user_name → userName
func ToCamelCase(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// Truncate 截断字符串，超长加省略号
// maxLen 包含省略号长度
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// Mask 手机号/身份证脱敏
// 示例：Mask("13812345678", 3, 4) → "138****5678"
func Mask(s string, head, tail int) string {
	if len(s) <= head+tail {
		return s
	}
	masked := strings.Repeat("*", len(s)-head-tail)
	return s[:head] + masked + s[len(s)-tail:]
}

// MD5Hash 计算字符串 MD5 值
func MD5Hash(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

// ContainsChinese 判断是否包含中文
func ContainsChinese(s string) bool {
	re := regexp.MustCompile(`[\p{Han}]`)
	return re.MatchString(s)
}

// SplitAndTrim 按分隔符拆分并去除空白
func SplitAndTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			result = append(result, t)
		}
	}
	return result
}

// Reverse 反转字符串（支持中文等 Unicode）
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// PadLeft 左填充
func PadLeft(s string, length int, pad string) string {
	if len(s) >= length {
		return s
	}
	return strings.Repeat(pad, length-len(s)) + s
}

// PadRight 右填充
func PadRight(s string, length int, pad string) string {
	if len(s) >= length {
		return s
	}
	return s + strings.Repeat(pad, length-len(s))
}

// Substring 安全截取子串（按 rune 处理，支持中文）
func Substring(s string, start, length int) string {
	runes := []rune(s)
	if start < 0 || start >= len(runes) {
		return ""
	}
	end := start + length
	if end > len(runes) {
		end = len(runes)
	}
	return string(runes[start:end])
}

// JoinNonEmpty 只拼接非空字符串
func JoinNonEmpty(sep string, parts ...string) string {
	var nonEmpty []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return strings.Join(nonEmpty, sep)
}

// FormatTemplate 简易字符串模板替换
// FormatTemplate("hello {name}", map[string]string{"name": "world"}) → "hello world"
func FormatTemplate(tpl string, vars map[string]string) string {
	result := tpl
	for k, v := range vars {
		result = strings.ReplaceAll(result, "{"+k+"}", v)
	}
	return result
}

// WordWrap 按宽度自动换行
func WordWrap(s string, width int) string {
	if width <= 0 {
		return s
	}
	var lines []string
	for len(s) > width {
		// 找最后一个空格
		idx := strings.LastIndex(s[:width], " ")
		if idx == -1 {
			idx = width
		} else {
			idx++
		}
		lines = append(lines, s[:idx])
		s = s[idx:]
	}
	if len(s) > 0 {
		lines = append(lines, s)
	}
	return strings.Join(lines, "\n")
}

// exampleUsage 内部示例函数（用于godoc）
func ExampleUsage() {
	// 字符串脱敏
	fmt.Println(Mask("13812345678", 3, 4)) // 138****5678

	// 驼峰转换
	fmt.Println(ToSnakeCase("userName"))    // user_name
	fmt.Println(ToCamelCase("user_name"))   // userName

	// 截断
	fmt.Println(Truncate("hello world", 8)) // hello...

	// 反转（支持中文）
	fmt.Println(Reverse("你好世界"))          // 界世好你

	// 模板替换
	fmt.Println(FormatTemplate("hi {name}, age {age}", map[string]string{"name": "Tom", "age": "18"}))
}
