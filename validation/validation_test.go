package validation

import (
	"testing"
)

func TestValidateStruct_Success(t *testing.T) {
	req := UserRequest{
		Username: "john123",
		Email:    "john@example.com",
		Phone:    "+8613800138000",
		Age:      25,
		Password: "Abc12345",
		Gender:   "male",
		Tags:     []string{"go", "backend"},
	}
	if err := ValidateStruct(req); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateStruct_Required(t *testing.T) {
	req := UserRequest{} // 全空
	err := ValidateStruct(req)
	if err == nil {
		t.Error("expected validation error")
	}
	t.Logf("validation error: %v", err)
}

func TestValidateStruct_PasswordWeak(t *testing.T) {
	req := UserRequest{
		Username: "john123",
		Email:    "john@example.com",
		Phone:    "+8613800138000",
		Age:      25,
		Password: "weakpass", // 无大写无数字
		Gender:   "male",
	}
	err := ValidateStruct(req)
	if err == nil {
		t.Error("expected password strength error")
	}
}

func TestIsEmail(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"test@example.com", true},
		{"invalid-email", false},
		{"", false},
		{"a@b.c", true},
	}
	for _, tt := range tests {
		if got := IsEmail(tt.input); got != tt.want {
			t.Errorf("IsEmail(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestIsPhone(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"13800138000", true},
		{"12345678901", true}, // 1开头11位即可
		{"1380013800", false},  // 10位
		{"23800138000", false}, // 不是1开头
	}
	for _, tt := range tests {
		if got := IsPhone(tt.input); got != tt.want {
			t.Errorf("IsPhone(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestValidateVar(t *testing.T) {
	// 合法值
	if err := ValidateVar(5, "gte=1,lte=10"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	// 超出范围
	if err := ValidateVar(15, "gte=1,lte=10"); err == nil {
		t.Error("expected error for out of range")
	}
}

func TestPageRequest(t *testing.T) {
	req := PageRequest{Page: 0, PageSize: 200}
	err := ValidateStruct(req)
	if err == nil {
		t.Error("expected validation error for invalid page")
	}
}
