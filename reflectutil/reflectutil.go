// Package reflectutil 提供反射相关工具函数。
// 包含：
//   1. 深拷贝任意类型
//   2. 结构体 Tag 解析
//   3. 结构体字段遍历
//   4. 类型判断工具
//   5. 结构体转 Map
//
// 注意：反射性能较低，仅在框架/中间件层使用，业务代码应避免。
package reflectutil

import (
	"fmt"
	"reflect"
	"strings"
)

// ============================
// 1. 深拷贝
// ============================

// DeepCopy 深拷贝任意类型的值（支持基本类型、struct、slice、map、pointer）
func DeepCopy(src any) any {
	if src == nil {
		return nil
	}
	srcVal := reflect.ValueOf(src)
	dstVal := deepCopyValue(srcVal)
	return dstVal.Interface()
}

func deepCopyValue(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Ptr:
		if v.IsNil() {
			return v
		}
		dst := reflect.New(v.Elem().Type())
		dst.Elem().Set(deepCopyValue(v.Elem()))
		return dst

	case reflect.Struct:
		dst := reflect.New(v.Type()).Elem()
		for i := 0; i < v.NumField(); i++ {
			if dst.Field(i).CanSet() {
				dst.Field(i).Set(deepCopyValue(v.Field(i)))
			}
		}
		return dst

	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		dst := reflect.MakeSlice(v.Type(), v.Len(), v.Cap())
		for i := 0; i < v.Len(); i++ {
			dst.Index(i).Set(deepCopyValue(v.Index(i)))
		}
		return dst

	case reflect.Map:
		if v.IsNil() {
			return v
		}
		dst := reflect.MakeMap(v.Type())
		for _, key := range v.MapKeys() {
			dst.SetMapIndex(deepCopyValue(key), deepCopyValue(v.MapIndex(key)))
		}
		return dst

	default:
		// 基本类型直接返回
		return v
	}
}

// ============================
// 2. Tag 解析
// ============================

// GetTagValue 获取结构体字段的 tag 值
// 示例：GetTagValue(User{}, "Username", "json") → "username,omitempty"
func GetTagValue(structVal any, fieldName, tagKey string) (string, bool) {
	t := reflect.TypeOf(structVal)
	// 如果是指针，取元素类型
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	field, ok := t.FieldByName(fieldName)
	if !ok {
		return "", false
	}
	tag := field.Tag.Get(tagKey)
	return tag, tag != ""
}

// ParseTag 解析 tag 值（如 "username,omitempty" → {"name": "username", "omitempty": "true"})
func ParseTag(tag string) map[string]string {
	parts := strings.Split(tag, ",")
	result := make(map[string]string)
	if len(parts) > 0 && parts[0] != "" {
		result["name"] = parts[0]
	}
	for _, p := range parts[1:] {
		result[p] = "true"
	}
	return result
}

// ============================
// 3. 结构体遍历
// ============================

// FieldInfo 字段信息
type FieldInfo struct {
	Name     string                 // Go 字段名
	Type     reflect.Type           // 字段类型
	Tag      reflect.StructTag      // 原始 tag
	Tags     map[string]map[string]string // 解析后的 tag（key→解析结果）
	Index    int                    // 字段索引
	Exported bool                   // 是否导出
}

// GetStructFields 获取结构体的所有字段信息
func GetStructFields(structVal any, tagKeys ...string) []FieldInfo {
	t := reflect.TypeOf(structVal)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	fields := make([]FieldInfo, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		info := FieldInfo{
			Name:     f.Name,
			Type:     f.Type,
			Tag:      f.Tag,
			Index:    i,
			Exported: f.IsExported(),
			Tags:     make(map[string]map[string]string),
		}

		for _, key := range tagKeys {
			if val := f.Tag.Get(key); val != "" {
				info.Tags[key] = ParseTag(val)
			}
		}

		fields = append(fields, info)
	}
	return fields
}

// ============================
// 4. 结构体转 Map
// ============================

// StructToMap 将结构体转为 map[string]any
// tagKey 指定用哪个 tag 作为 map 的 key，无 tag 则用字段名
func StructToMap(structVal any, tagKey string) map[string]any {
	v := reflect.ValueOf(structVal)
	t := reflect.TypeOf(structVal)

	if t.Kind() == reflect.Ptr {
		v = v.Elem()
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	result := make(map[string]any)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// 跳过未导出字段
		if !field.IsExported() {
			continue
		}

		// 跳过零值
		if value.IsZero() {
			continue
		}

		key := field.Name
		if tagKey != "" {
			if tagVal := field.Tag.Get(tagKey); tagVal != "" {
				key = strings.Split(tagVal, ",")[0]
			}
		}

		result[key] = value.Interface()
	}
	return result
}

// ============================
// 5. 类型判断工具
// ============================

// IsNil 安全判断值是否为 nil（支持 interface、pointer、slice、map、channel、func）
func IsNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
		return rv.IsNil()
	}
	return false
}

// IsZero 判断值是否为零值
func IsZero(v any) bool {
	if v == nil {
		return true
	}
	return reflect.ValueOf(v).IsZero()
}

// TypeName 获取值的类型名
func TypeName(v any) string {
	if v == nil {
		return "nil"
	}
	return reflect.TypeOf(v).String()
}

// KindName 获取值的 Kind 名称
func KindName(v any) string {
	if v == nil {
		return "nil"
	}
	return reflect.TypeOf(v).Kind().String()
}

// HasMethod 判断类型是否拥有指定方法
func HasMethod(v any, methodName string) bool {
	t := reflect.TypeOf(v)
	_, ok := t.MethodByName(methodName)
	return ok
}

// ============================
// 6. 动态调用
// ============================

// CallMethod 动态调用方法
func CallMethod(obj any, methodName string, args ...any) ([]any, error) {
	v := reflect.ValueOf(obj)
	m := v.MethodByName(methodName)
	if !m.IsValid() {
		return nil, fmt.Errorf("method %s not found", methodName)
	}

	in := make([]reflect.Value, len(args))
	for i, arg := range args {
		in[i] = reflect.ValueOf(arg)
	}

	results := m.Call(in)
	out := make([]any, len(results))
	for i, r := range results {
		out[i] = r.Interface()
	}
	return out, nil
}
