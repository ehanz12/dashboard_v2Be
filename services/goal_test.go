package services

import "testing"

func TestComputeGoalProgress(t *testing.T) {
	cases := []struct {
		current float64
		target  float64
		want    int
	}{
		{0, 100, 0},
		{25, 100, 25},
		{99.6, 100, 100},
		{150, 100, 100},
		{10, 0, 0},
	}
	for _, c := range cases {
		if got := computeGoalProgress(c.current, c.target); got != c.want {
			t.Fatalf("progress(%v, %v) = %d, want %d", c.current, c.target, got, c.want)
		}
	}
}

func TestValidateGoal(t *testing.T) {
	if err := validateGoal("", 100, 0); err == nil {
		t.Fatal("expected error for empty title")
	}
	if err := validateGoal("Dana Darurat", 0, 0); err == nil {
		t.Fatal("expected error for zero target")
	}
	if err := validateGoal("Dana Darurat", 100, -1); err == nil {
		t.Fatal("expected error for negative current amount")
	}
	if err := validateGoal("Dana Darurat", 100, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
