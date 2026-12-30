package services

import (
	"testing"
	"time"

	"be_dashboard/utils"
)

func TestDaysBetween(t *testing.T) {
	today := time.Date(2026, time.January, 10, 0, 0, 0, 0, utils.Jakarta)

	tests := []struct {
		due  time.Time
		want int
	}{
		{time.Date(2026, time.January, 10, 0, 0, 0, 0, utils.Jakarta), 0},
		{time.Date(2026, time.January, 15, 0, 0, 0, 0, utils.Jakarta), 5},
		{time.Date(2026, time.January, 16, 0, 0, 0, 0, utils.Jakarta), 6},
		{time.Date(2026, time.January, 9, 0, 0, 0, 0, utils.Jakarta), -1},
	}

	for _, tt := range tests {
		if got := daysBetween(today, tt.due); got != tt.want {
			t.Fatalf("daysBetween(%s, %s) = %d, want %d", today, tt.due, got, tt.want)
		}
	}
}

func TestBuildTaskReminderMessage(t *testing.T) {
	due := time.Date(2026, time.January, 15, 0, 0, 0, 0, utils.Jakarta)

	title, body := BuildTaskReminderMessage("Laporan Q1", 5, due)
	if title != "Tugas Jatuh Tempo H-5" {
		t.Fatalf("unexpected title: %q", title)
	}
	if body != "\"Laporan Q1\" jatuh tempo dalam 5 hari (15 Jan 2026)." {
		t.Fatalf("unexpected body: %q", body)
	}

	title, body = BuildTaskReminderMessage("Laporan Q1", 1, due)
	if title != "Tugas Jatuh Tempo Besok" {
		t.Fatalf("unexpected title: %q", title)
	}
	if body != "\"Laporan Q1\" jatuh tempo besok (15 Jan 2026)." {
		t.Fatalf("unexpected body: %q", body)
	}

	title, body = BuildTaskReminderMessage("Laporan Q1", 0, due)
	if title != "Tugas Jatuh Tempo Hari Ini" {
		t.Fatalf("unexpected title: %q", title)
	}
	if body != "\"Laporan Q1\" harus selesai hari ini (15 Jan 2026)." {
		t.Fatalf("unexpected body: %q", body)
	}
}
