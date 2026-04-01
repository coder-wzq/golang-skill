package reflectutil

import (
	"testing"
)

type TestUser struct {
	Name     string `json:"name" validate:"required"`
	Age      int    `json:"age" validate:"gte=0"`
	Email    string `json:"email"`
	internal string // 未导出
}

func (u TestUser) Greet() string {
	return "hello " + u.Name
}

func TestDeepCopy(t *testing.T) {
	original := TestUser{Name: "Tom", Age: 18}
	copied := DeepCopy(original).(TestUser)

	if copied.Name != "Tom" || copied.Age != 18 {
		t.Errorf("DeepCopy() = %v", copied)
	}

	// 修改拷贝不影响原始
	copied.Name = "Jerry"
	if original.Name != "Tom" {
		t.Error("original should not be modified")
	}
}

func TestDeepCopySlice(t *testing.T) {
	original := []int{1, 2, 3}
	copied := DeepCopy(original).([]int)
	copied[0] = 99
	if original[0] != 1 {
		t.Error("original slice should not be modified")
	}
}

func TestDeepCopyMap(t *testing.T) {
	original := map[string]int{"a": 1, "b": 2}
	copied := DeepCopy(original).(map[string]int)
	copied["a"] = 99
	if original["a"] != 1 {
		t.Error("original map should not be modified")
	}
}

func TestGetTagValue(t *testing.T) {
	tag, ok := GetTagValue(TestUser{}, "Name", "json")
	if !ok || tag != "name" {
		t.Errorf("GetTagValue() = %q, %v", tag, ok)
	}

	tag, ok = GetTagValue(TestUser{}, "Age", "validate")
	if !ok || tag != "gte=0" {
		t.Errorf("GetTagValue() = %q, %v", tag, ok)
	}
}

func TestParseTag(t *testing.T) {
	parsed := ParseTag("username,omitempty")
	if parsed["name"] != "username" {
		t.Errorf("name = %q", parsed["name"])
	}
	if parsed["omitempty"] != "true" {
		t.Errorf("omitempty = %q", parsed["omitempty"])
	}
}

func TestGetStructFields(t *testing.T) {
	fields := GetStructFields(TestUser{}, "json", "validate")
	if len(fields) != 4 { // Name, Age, Email, internal
		t.Errorf("fields count = %d, want 4", len(fields))
	}

	// Name 字段
	nameField := fields[0]
	if nameField.Name != "Name" {
		t.Errorf("field name = %q", nameField.Name)
	}
	if nameField.Tags["json"]["name"] != "name" {
		t.Errorf("json tag = %v", nameField.Tags["json"])
	}
}

func TestStructToMap(t *testing.T) {
	u := TestUser{Name: "Tom", Age: 18, Email: "tom@example.com"}
	m := StructToMap(u, "json")

	if m["name"] != "Tom" {
		t.Errorf("name = %v", m["name"])
	}
	if m["age"] != 18 {
		t.Errorf("age = %v", m["age"])
	}
	// internal 是未导出的，不应出现
	if _, ok := m["internal"]; ok {
		t.Error("unexported field should not be in map")
	}
}

func TestIsNil(t *testing.T) {
	if !IsNil(nil) {
		t.Error("nil should be nil")
	}
	if IsNil(42) {
		t.Error("42 should not be nil")
	}

	var p *int
	if !IsNil(p) {
		t.Error("nil pointer should be nil")
	}
}

func TestTypeName(t *testing.T) {
	if got := TypeName(42); got != "int" {
		t.Errorf("TypeName(42) = %q, want int", got)
	}
	if got := TypeName(nil); got != "nil" {
		t.Errorf("TypeName(nil) = %q, want nil", got)
	}
}

func TestHasMethod(t *testing.T) {
	u := TestUser{Name: "Tom"}
	if !HasMethod(u, "Greet") {
		t.Error("should have Greet method")
	}
	if HasMethod(u, "NonExistent") {
		t.Error("should not have NonExistent method")
	}
}

func TestCallMethod(t *testing.T) {
	u := TestUser{Name: "Tom"}
	results, err := CallMethod(u, "Greet")
	if err != nil {
		t.Fatalf("CallMethod error: %v", err)
	}
	if len(results) != 1 || results[0] != "hello Tom" {
		t.Errorf("CallMethod() = %v", results)
	}
}
