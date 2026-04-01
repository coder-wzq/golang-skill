package functional

import (
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	got := Map([]int{1, 2, 3}, func(n int) int { return n * n })
	want := []int{1, 4, 9}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("Map()[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestFilter(t *testing.T) {
	got := Filter([]int{1, 2, 3, 4, 5}, func(n int) bool { return n%2 == 0 })
	if len(got) != 2 || got[0] != 2 || got[1] != 4 {
		t.Errorf("Filter() = %v, want [2, 4]", got)
	}
}

func TestReduce(t *testing.T) {
	got := Reduce([]int{1, 2, 3, 4}, func(acc, n int) int { return acc + n }, 0)
	if got != 10 {
		t.Errorf("Reduce() = %d, want 10", got)
	}
}

func TestCompose(t *testing.T) {
	addOne := func(n int) int { return n + 1 }
	timesTwo := func(n int) int { return n * 2 }

	// Compose(addOne, timesTwo)(3) = addOne(timesTwo(3)) = addOne(6) = 7
	f := Compose(addOne, timesTwo)
	if got := f(3); got != 7 {
		t.Errorf("Compose() = %d, want 7", got)
	}
}

func TestPipe(t *testing.T) {
	addOne := func(n int) int { return n + 1 }
	timesTwo := func(n int) int { return n * 2 }

	// Pipe(addOne, timesTwo)(3) = timesTwo(addOne(3)) = timesTwo(4) = 8
	f := Pipe(addOne, timesTwo)
	if got := f(3); got != 8 {
		t.Errorf("Pipe() = %d, want 8", got)
	}
}

func TestCurry2(t *testing.T) {
	add := func(a, b int) int { return a + b }
	curried := Curry2(add)
	add5 := curried(5)
	if got := add5(3); got != 8 {
		t.Errorf("Curry2() = %d, want 8", got)
	}
}

func TestMemoize(t *testing.T) {
	callCount := 0
	fib := Memoize(func(n int) int {
		callCount++
		if n <= 1 {
			return n
		}
		return fib(n-1) + fib(n-2)
	})

	// fib(10) = 55
	if got := fib(10); got != 55 {
		t.Errorf("fib(10) = %d, want 55", got)
	}
	// 第二次应该从缓存取
	fib(10)
	if callCount > 11 {
		t.Errorf("callCount = %d, memoization not working", callCount)
	}
}

func TestMaybe(t *testing.T) {
	s := Some(42)
	n := None[int]()

	if s.IsNone() {
		t.Error("Some should not be None")
	}
	if n.IsSome() {
		t.Error("None should not be Some")
	}
	if s.Get() != 42 {
		t.Errorf("Get() = %d, want 42", s.Get())
	}
	if n.GetOrElse(99) != 99 {
		t.Errorf("GetOrElse() = %d, want 99", n.GetOrElse(99))
	}
}

func TestMapMaybe(t *testing.T) {
	s := Some("hello")
	got := MapMaybe(s, strings.ToUpper)
	if got.Get() != "HELLO" {
		t.Errorf("MapMaybe() = %q, want HELLO", got.Get())
	}

	n := None[string]()
	got = MapMaybe(n, strings.ToUpper)
	if got.IsSome() {
		t.Error("MapMaybe(None) should be None")
	}
}

func TestEither(t *testing.T) {
	r := Right[error, int](42)
	l := Left[error, int](nil)

	if !r.IsRight() {
		t.Error("should be Right")
	}
	if r.GetRight() != 42 {
		t.Errorf("GetRight() = %d, want 42", r.GetRight())
	}
	if !l.IsLeft() {
		t.Error("should be Left")
	}
}

func TestTernary(t *testing.T) {
	got := Ternary(1 > 0, "yes", "no")
	if got != "yes" {
		t.Errorf("Ternary() = %q, want yes", got)
	}
}

func TestCoalesce(t *testing.T) {
	var zero int
	if got := Coalesce(zero, zero, 42, 100); got != 42 {
		t.Errorf("Coalesce() = %d, want 42", got)
	}
}

func TestFlatMap(t *testing.T) {
	got := FlatMap([]int{1, 2, 3}, func(n int) []int {
		return []int{n, n * 10}
	})
	if len(got) != 6 || got[0] != 1 || got[1] != 10 {
		t.Errorf("FlatMap() = %v", got)
	}
}
