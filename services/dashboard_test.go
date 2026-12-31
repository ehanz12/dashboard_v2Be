package services

import "testing"

func TestComputeSafeToSpend(t *testing.T) {
	dailyAvg, safe := computeSafeToSpend(1_000_000, 1_500_000, 10)
	if dailyAvg != 50_000 {
		t.Fatalf("expected daily average 50000, got %v", dailyAvg)
	}
	// projected = 50.000 * 10 = 500.000, discretionary = 500.000, safe/day = 50.000
	if safe != 50_000 {
		t.Fatalf("expected safe to spend 50000, got %v", safe)
	}

	_, negative := computeSafeToSpend(100_000, 3_000_000, 10)
	if negative != 0 {
		t.Fatalf("expected 0 when balance is below projected spending, got %v", negative)
	}

	_, noDays := computeSafeToSpend(500_000, 0, 0)
	if noDays != 500_000 {
		t.Fatalf("expected guarded daysRemaining to yield 500000, got %v", noDays)
	}
}

func TestBuildDispatchMessage(t *testing.T) {
	msg := buildDispatchMessage(45_000, 10_000, 2, 1, 0, 12)
	if msg == "" {
		t.Fatal("expected non-empty dispatch message")
	}
	over := buildDispatchMessage(0, 90_000, 0, 0, 0, 12)
	if over == "" {
		t.Fatal("expected non-empty overspend message")
	}
}

func TestFormatRupiah(t *testing.T) {
	if got := formatRupiah(1234567); got != "1.234.567" {
		t.Fatalf("unexpected format: %s", got)
	}
	if got := formatRupiah(999); got != "999" {
		t.Fatalf("unexpected format: %s", got)
	}
}
