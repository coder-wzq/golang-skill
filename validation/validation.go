// Package validation 提供参数校验最佳实践。
// 使用 go-playground/validator/v10，结合 Gin 框架做结构体绑定校验。
// 包含：
//   1. 基础结构体校验 tag 用法
//   2. 自定义校验器
//   3. 中文错误信息翻译
//   4. 校验工具函数
//
// 第三方库：github.com/go-playground/validator/v10
package validation

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

// 全局校验器实例（线程安全）
var validate *validator.Validate

func init() {
	validate = validator.New()

	// 注册自定义 tag 名称解析（使用 json tag 作为字段名）
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := fld.Tag.Get("json")
		if name == "" || name == "-" {
			return fld.Name
		}
		return strings.Split(name, ",")[0]
	})

	// 注册自定义校验规则
	registerCustomValidators()
}

// ============================
// 1. 基础校验 Tag 用法示例
// ============================

// UserRequest 用户注册请求，展示常用校验 tag
type UserRequest struct {
	Username string `json:"username" validate:"required,min=3,max=32,alphanum"`    // 必填，3-32位字母数字
	Email    string `json:"email" validate:"required,email"`                        // 必填，邮箱格式
	Phone    string `json:"phone" validate:"required,e164"`                         // E.164格式手机号
	Age      int    `json:"age" validate:"required,gte=1,lte=150"`                  // 1-150
	Password string `json:"password" validate:"required,min=8,max=64,password_strong"` // 自定义强密码
	Gender   string `json:"gender" validate:"required,oneof=male female other"`      // 枚举值
	Role     string `json:"role" validate:"omitempty,oneof=admin user guest"`        // 可选
	Tags     []string `json:"tags" validate:"max=10,dive,min=1,max=20"`              // 最多10个标签，每个1-20字符
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// PageRequest 分页请求
type PageRequest struct {
	Page     int    `json:"page" validate:"omitempty,gte=1"`           // 默认1
	PageSize int    `json:"page_size" validate:"omitempty,gte=1,lte=100"` // 默认20，最大100
	Sort     string `json:"sort" validate:"omitempty,oneof=asc desc"`
}

// ============================
// 2. 自定义校验规则
// ============================

func registerCustomValidators() {
	// 密码强度校验：至少包含大小写字母、数字
	validate.RegisterValidation("password_strong", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		var hasUpper, hasLower, hasDigit bool
		for _, r := range password {
			switch {
			case unicode.IsUpper(r):
				hasUpper = true
			case unicode.IsLower(r):
				hasLower = true
			case unicode.IsDigit(r):
				hasDigit = true
			}
		}
		return hasUpper && hasLower && hasDigit
	})

	// 手机号校验（中国大陆）
	validate.RegisterValidation("cn_mobile", func(fl validator.FieldLevel) bool {
		phone := fl.Field().String()
		if len(phone) != 11 {
			return false
		}
		if phone[0] != '1' {
			return false
		}
		for _, r := range phone {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	})

	// 身份证号校验（简化版18位）
	validate.RegisterValidation("cn_idcard", func(fl validator.FieldLevel) bool {
		id := fl.Field().String()
		if len(id) != 18 {
			return false
		}
		for i, r := range id {
			if i == len(id)-1 && (r == 'X' || r == 'x') {
				continue // 最后一位可能是X
			}
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	})

	// 不能包含空格
	validate.RegisterValidation("no_space", func(fl validator.FieldLevel) bool {
		return !strings.Contains(fl.Field().String(), " ")
	})
}

// ============================
// 3. 校验函数
// ============================

// ValidateStruct 校验结构体，返回友好的错误信息
func ValidateStruct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	// 将 validator 错误转为可读信息
	if ve, ok := err.(validator.ValidationErrors); ok {
		msgs := make([]string, 0, len(ve))
		for _, fe := range ve {
			msgs = append(msgs, formatFieldError(fe))
		}
		return fmt.Errorf("%s", strings.Join(msgs, "; "))
	}
	return err
}

// ValidateVar 校验单个变量
func ValidateVar(field any, tag string) error {
	return validate.Var(field, tag)
}

// formatFieldError 格式化字段错误为中文
func formatFieldError(fe validator.FieldError) string {
	field := fe.Field()

	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s 不能为空", field)
	case "min":
		return fmt.Sprintf("%s 长度不能小于 %s", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s 长度不能大于 %s", field, fe.Param())
	case "email":
		return fmt.Sprintf("%s 格式不正确", field)
	case "gte":
		return fmt.Sprintf("%s 不能小于 %s", field, fe.Param())
	case "lte":
		return fmt.Sprintf("%s 不能大于 %s", field, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s 必须是以下值之一: %s", field, fe.Param())
	case "alphanum":
		return fmt.Sprintf("%s 只能包含字母和数字", field)
	case "e164":
		return fmt.Sprintf("%s 格式不正确", field)
	case "password_strong":
		return fmt.Sprintf("%s 必须包含大小写字母和数字", field)
	case "cn_mobile":
		return fmt.Sprintf("%s 不是有效的手机号", field)
	case "cn_idcard":
		return fmt.Sprintf("%s 不是有效的身份证号", field)
	case "no_space":
		return fmt.Sprintf("%s 不能包含空格", field)
	default:
		return fmt.Sprintf("%s 校验失败 (%s)", field, fe.Tag())
	}
}

// ============================
// 4. 校验工具函数
// ============================

// IsEmail 判断是否为有效邮箱
func IsEmail(s string) bool {
	return validate.Var(s, "email") == nil
}

// IsPhone 判断是否为有效手机号（中国大陆）
func IsPhone(s string) bool {
	return validate.Var(s, "cn_mobile") == nil
}

// IsURL 判断是否为有效 URL
func IsURL(s string) bool {
	return validate.Var(s, "url") == nil
}

// IsIP 判断是否为有效 IP 地址
func IsIP(s string) bool {
	return validate.Var(s, "ip") == nil
}

// GetValidator 获取全局 validator 实例（用于自定义扩展）
func GetValidator() *validator.Validate {
	return validate
}
