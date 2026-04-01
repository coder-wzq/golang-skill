package sliceutil

import (
	"testing"
)

func TestContains(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	if !Contains(s, 3) {
		t.Error("should contain 3")
	}
	if Contains(s, 6) {
		t.Error("should not contain 6")
	}
}

func TestFilter(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	evens := Filter(s, func(n int) bool { return n%2 == 0 })
	if len(evens) != 2 || evens[0] != 2 || evens[1] != 4 {
		t.Errorf("Filter evens = %v, want [2, 4]", evens)
	}
}

func TestMap(t *testing.T) {
	s := []int{1, 2, 3}
	doubled := Map(s, func(n int) int { return n * 2 })
	if len(doubled) != 3 || doubled[2] != 6 {
		t.Errorf("Map doubled = %v, want [2, 4, 6]", doubled)
	}
}

func TestReduce(t *testing.T) {
	s := []int{1, 2, 3, 4}
	sum := Reduce(s, func(acc, n int) int { return acc + n }, 0)
	if sum != 10 {
		t.Errorf("Reduce sum = %d, want 10", sum)
	}
}

func TestUnique(t *testing.T) {
	s := []int{1, 2, 2, 3, 3, 3}
	got := Unique(s)
	if len(got) != 3 {
		t.Errorf("Unique = %v, want 3 elements", got)
	}
}

func TestChunk(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	chunks := Chunk(s, 2)
	if len(chunks) != 3 {
		t.Fatalf("Chunk() len = %d, want 3", len(chunks))
	}
	if len(chunks[2]) != 1 {
		t.Errorf("last chunk = %v, want [5]", chunks[2])
	}
}

func TestGroupBy(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6}
	groups := GroupBy(s, func(n int) string {
		if n%2 == 0 {
			return "even"
		}
		return "odd"
	})
	if len(groups["even"]) != 3 || len(groups["odd"]) != 3 {
		t.Errorf("GroupBy = %v", groups)
	}
}

func TestFirstN(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	got := FirstN(s, 3)
	if len(got) != 3 || got[2] != 3 {
		t.Errorf("FirstN(3) = %v", got)
	}
	// 超过长度
	got = FirstN(s, 10)
	if len(got) != 5 {
		t.Errorf("FirstN(10) should return all, got %d", len(got))
	}
}

func TestReverse(t *testing.T) {
	s := []int{1, 2, 3}
	got := Reverse(s)
	if got[0] != 3 || got[2] != 1 {
		t.Errorf("Reverse() = %v", got)
	}
	// 原切片不变
	if s[0] != 1 {
		t.Error("original slice was modified")
	}
}

func TestIntersection(t *testing.T) {
	a := []int{1, 2, 3, 4}
	b := []int{3, 4, 5, 6}
	got := Intersection(a, b)
	if len(got) != 2 {
		t.Errorf("Intersection = %v, want 2 elements", got)
	}
}

func TestToMap(t *testing.T) {
	s := []string{"a", "b", "c"}
	m := ToMap(s)
	if len(m) != 3 {
		t.Errorf("ToMap len = %d, want 3", len(m))
	}
	if _, ok := m["b"]; !ok {
		t.Error("should contain 'b'")
	}
}
