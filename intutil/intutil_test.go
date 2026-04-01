package intutil

import "testing"

func TestClamp(t *testing.T) {
	if got := Clamp(15, 0, 10); got != 10 {
		t.Errorf("Clamp(15, 0, 10) = %d, want 10", got)
	}
	if got := Clamp(-5, 0, 10); got != 0 {
		t.Errorf("Clamp(-5, 0, 10) = %d, want 0", got)
	}
	if got := Clamp(5, 0, 10); got != 5 {
		t.Errorf("Clamp(5, 0, 10) = %d, want 5", got)
	}
}

func TestMin(t *testing.T) {
	if got := Min(3, 5); got != 3 {
		t.Errorf("Min(3,5) = %d, want 3", got)
	}
}

func TestMax(t *testing.T) {
	if got := Max(3, 5); got != 5 {
		t.Errorf("Max(3,5) = %d, want 5", got)
	}
}

func TestAbs(t *testing.T) {
	if got := Abs(-42); got != 42 {
		t.Errorf("Abs(-42) = %d, want 42", got)
	}
	if got := Abs(0); got != 0 {
		t.Errorf("Abs(0) = %d, want 0", got)
	}
}

func TestSum(t *testing.T) {
	got := Sum([]int{1, 2, 3, 4, 5})
	if got != 15 {
		t.Errorf("Sum() = %d, want 15", got)
	}
}

func TestAvg(t *testing.T) {
	got := Avg([]int{2, 4, 6})
	if got != 4.0 {
		t.Errorf("Avg() = %f, want 4.0", got)
	}
}

func TestGCD(t *testing.T) {
	if got := GCD(12, 8); got != 4 {
		t.Errorf("GCD(12, 8) = %d, want 4", got)
	}
}

func TestLCM(t *testing.T) {
	if got := LCM(4, 6); got != 12 {
		t.Errorf("LCM(4, 6) = %d, want 12", got)
	}
}

func TestPercent(t *testing.T) {
	got := Percent(25, 100)
	if got != 25.0 {
		t.Errorf("Percent(25,100) = %f, want 25.0", got)
	}
}

func TestPow(t *testing.T) {
	if got := Pow(2, 10); got != 1024 {
		t.Errorf("Pow(2,10) = %d, want 1024", got)
	}
}
