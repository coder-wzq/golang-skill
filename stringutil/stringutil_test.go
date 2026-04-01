package stringutil

import "testing"

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"", true},
		{"  ", true},
		{"hello", false},
		{" hello ", false},
	}
	for _, tt := range tests {
		if got := IsEmpty(tt.input); got != tt.want {
			t.Errorf("IsEmpty(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"userName", "user_name"},
		{"ID", "i_d"},
		{"HTTPSConnection", "h_t_t_p_s_connection"},
		{"simple", "simple"},
	}
	for _, tt := range tests {
		if got := ToSnakeCase(tt.input); got != tt.want {
			t.Errorf("ToSnakeCase(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input  string
		maxLen int
		want   string
	}{
		{"hello", 10, "hello"},
		{"hello world", 8, "hello..."},
		{"ab", 2, "ab"},
	}
	for _, tt := range tests {
		if got := Truncate(tt.input, tt.maxLen); got != tt.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
		}
	}
}

func TestMask(t *testing.T) {
	got := Mask("13812345678", 3, 4)
	if got != "138****5678" {
		t.Errorf("Mask() = %q, want %q", got, "138****5678")
	}
}

func TestSubstring(t *testing.T) {
	got := Substring("你好世界", 1, 2)
	if got != "好世" {
		t.Errorf("Substring() = %q, want %q", got, "好世")
	}
}

func TestSplitAndTrim(t *testing.T) {
	got := SplitAndTrim(" a , b , , c ", ",")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: %v vs %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestJoinNonEmpty(t *testing.T) {
	got := JoinNonEmpty("-", "", "hello", "", "world")
	if got != "hello-world" {
		t.Errorf("JoinNonEmpty() = %q, want %q", got, "hello-world")
	}
}

func TestReverse(t *testing.T) {
	if got := Reverse("abcd"); got != "dcba" {
		t.Errorf("Reverse(abcd) = %q", got)
	}
	if got := Reverse("你好"); got != "好你" {
		t.Errorf("Reverse(你好) = %q", got)
	}
}

func TestPadLeft(t *testing.T) {
	if got := PadLeft("5", 3, "0"); got != "005" {
		t.Errorf("PadLeft() = %q, want %q", got, "005")
	}
}
