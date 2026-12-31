package services

import (
	"testing"
	"time"

	"be_dashboard/utils"
)

func TestAdvanceRecurringDate(t *testing.T) {
	jan31 := time.Date(2026, time.January, 31, 0, 0, 0, 0, utils.Jakarta)

	// Monthly with anchor 31 harus clamp ke akhir Februari lalu kembali ke 31 Maret.
	feb := advanceRecurringDate(jan31, "monthly", 31)
	if feb.Format("2006-01-02") != "2026-02-28" {
		t.Fatalf("expected 2026-02-28, got %s", feb.Format("2006-01-02"))
	}
	mar := advanceRecurringDate(feb, "monthly", 31)
	if mar.Format("2006-01-02") != "2026-03-31" {
		t.Fatalf("expected 2026-03-31, got %s", mar.Format("2006-01-02"))
	}

	// Tahun kabisat: 31 Jan 2024 -> 29 Feb 2024.
	leapJan := time.Date(2024, time.January, 31, 0, 0, 0, 0, utils.Jakarta)
	leapFeb := advanceRecurringDate(leapJan, "monthly", 31)
	if leapFeb.Format("2006-01-02") != "2024-02-29" {
		t.Fatalf("expected 2024-02-29, got %s", leapFeb.Format("2006-01-02"))
	}

	if got := advanceRecurringDate(jan31, "weekly", 31); got.Format("2006-01-02") != "2026-02-07" {
		t.Fatalf("expected 2026-02-07, got %s", got.Format("2006-01-02"))
	}
	if got := advanceRecurringDate(jan31, "yearly", 31); got.Format("2006-01-02") != "2027-01-31" {
		t.Fatalf("expected 2027-01-31, got %s", got.Format("2006-01-02"))
	}
}

func TestValidateRecurringFields(t *testing.T) {
	if err := validateRecurringFields(1000, "expense", "monthly"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := validateRecurringFields(0, "expense", "monthly"); err == nil {
		t.Fatal("expected error for zero amount")
	}
	if err := validateRecurringFields(1000, "transfer", "monthly"); err == nil {
		t.Fatal("expected error for invalid type")
	}
	if err := validateRecurringFields(1000, "expense", "hourly"); err == nil {
		t.Fatal("expected error for invalid frequency")
	}
}
