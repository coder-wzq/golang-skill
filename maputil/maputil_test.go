package maputil

import "testing"

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	keys := Keys(m)
	if len(keys) != 3 {
		t.Errorf("Keys() len = %d, want 3", len(keys))
	}
}

func TestValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	vals := Values(m)
	if len(vals) != 2 {
		t.Errorf("Values() len = %d, want 2", len(vals))
	}
}

func TestMerge(t *testing.T) {
	a := map[string]int{"a": 1}
	b := map[string]int{"b": 2}
	c := map[string]int{"a": 10} // 覆盖
	got := Merge(a, b, c)
	if got["a"] != 10 || got["b"] != 2 {
		t.Errorf("Merge() = %v", got)
	}
}

func TestInvert(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	got := Invert(m)
	if got[1] != "a" || got[2] != "b" {
		t.Errorf("Invert() = %v", got)
	}
}

func TestFilter(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Filter(m, func(k string, v int) bool { return v > 1 })
	if len(got) != 2 {
		t.Errorf("Filter() = %v, want 2 elements", got)
	}
}

func TestHasAllKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	if !HasAllKeys(m, "a", "b") {
		t.Error("should have all keys")
	}
	if HasAllKeys(m, "a", "d") {
		t.Error("should not have all keys")
	}
}

func TestOmit(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Omit(m, "b")
	if _, ok := got["b"]; ok {
		t.Error("should not contain 'b'")
	}
	if len(got) != 2 {
		t.Errorf("Omit() len = %d, want 2", len(got))
	}
}

func TestDefaultValue(t *testing.T) {
	m := map[string]int{"a": 1}
	if got := DefaultValue(m, "a", 99); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
	if got := DefaultValue(m, "b", 99); got != 99 {
		t.Errorf("got %d, want 99", got)
	}
}

func TestCountValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 1}
	counts := CountValues(m)
	if counts[1] != 2 || counts[2] != 1 {
		t.Errorf("CountValues() = %v", counts)
	}
}
