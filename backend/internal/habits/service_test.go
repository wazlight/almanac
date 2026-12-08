package habits

import (
	"testing"

	"almanac/internal/storage"
)

func TestHabitsDateIsolationAndStreaks(t *testing.T) {
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	svc := NewService(db)
	h, err := svc.Create("Чтение 20 минут", "focus")
	if err != nil {
		t.Fatalf("create habit: %v", err)
	}

	if err := svc.SetCheckIn(h.ID, "2026-12-06", true); err != nil {
		t.Fatalf("check-in 06: %v", err)
	}
	if err := svc.SetCheckIn(h.ID, "2026-12-07", true); err != nil {
		t.Fatalf("check-in 07: %v", err)
	}
	if err := svc.SetCheckIn(h.ID, "2026-12-08", true); err != nil {
		t.Fatalf("check-in 08: %v", err)
	}

	day08, err := svc.ListForDate("2026-12-08")
	if err != nil {
		t.Fatalf("list 08: %v", err)
	}
	if day08.Completed != 1 || !day08.Habits[0].Completed {
		t.Fatalf("expected habit completed on 2026-12-08")
	}
	if day08.Habits[0].CurrentStreak != 3 || day08.Habits[0].BestStreak != 3 {
		t.Fatalf("expected streak 3/3, got %d/%d", day08.Habits[0].CurrentStreak, day08.Habits[0].BestStreak)
	}

	// Verify another day without check-in is strictly isolated.
	day05, err := svc.ListForDate("2026-12-05")
	if err != nil {
		t.Fatalf("list 05: %v", err)
	}
	if day05.Completed != 0 || day05.Habits[0].Completed {
		t.Fatalf("expected habit NOT completed on 2026-12-05")
	}

	overview, err := svc.MonthOverview("2026-12")
	if err != nil {
		t.Fatalf("month overview: %v", err)
	}
	if len(overview) != 31 {
		t.Fatalf("expected 31 days in Dec, got %d", len(overview))
	}
	if overview[7].Completed != 1 || overview[4].Completed != 0 {
		t.Fatalf("unexpected overview counts: day08=%d day05=%d", overview[7].Completed, overview[4].Completed)
	}
}
