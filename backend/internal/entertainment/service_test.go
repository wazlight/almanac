package entertainment

import (
	"testing"

	"almanac/internal/storage"
)

func TestEntertainmentDeterminismAndActions(t *testing.T) {
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	svc := NewService(db)

	// Before user actions, Tarot & Dice must be empty.
	d1, err := svc.GetDaily("2026-12-08", "sagittarius")
	if err != nil {
		t.Fatalf("get daily: %v", err)
	}
	if len(d1.TarotDraws) != 0 || len(d1.DiceRolls) != 0 {
		t.Fatalf("expected no draws/rolls before user actions")
	}
	if d1.Disclaimer == "" || d1.Horoscope == nil {
		t.Fatalf("expected disclaimer and deterministic horoscope")
	}

	// Deterministic across calls for the same date & sign.
	d1Again, _ := svc.GetDaily("2026-12-08", "sagittarius")
	if d1.Intention.Statement != d1Again.Intention.Statement || d1.Horoscope.Summary != d1Again.Horoscope.Summary {
		t.Fatalf("expected deterministic daily intention and horoscope")
	}

	// Draw up to MaxTarotPerDay without duplicates.
	seenCards := map[int]bool{}
	for i := 1; i <= MaxTarotPerDay; i++ {
		draw, err := svc.DrawTarot("2026-12-08")
		if err != nil {
			t.Fatalf("draw #%d failed: %v", i, err)
		}
		if i == 1 && !draw.IsPrimary {
			t.Fatalf("first draw must be primary")
		}
		if i > 1 && draw.IsPrimary {
			t.Fatalf("subsequent draw must not be primary")
		}
		if seenCards[draw.Card.Index] {
			t.Fatalf("duplicate card %d on same date", draw.Card.Index)
		}
		seenCards[draw.Card.Index] = true
	}

	// 6th draw on same date must fail per rule.
	if _, err := svc.DrawTarot("2026-12-08"); err == nil {
		t.Fatalf("expected error after exceeding daily tarot limit")
	}

	// Dice rolls are unlimited and scoped by date.
	roll, err := svc.RollDice("2026-12-08", 6, "Выпить кофе?")
	if err != nil {
		t.Fatalf("roll dice: %v", err)
	}
	if roll.Value < 1 || roll.Value > 6 {
		t.Fatalf("unexpected d6 value: %d", roll.Value)
	}

	otherDay, err := svc.GetDaily("2026-12-09", "sagittarius")
	if err != nil {
		t.Fatalf("get other day: %v", err)
	}
	if len(otherDay.TarotDraws) != 0 || len(otherDay.DiceRolls) != 0 {
		t.Fatalf("expected other day to have empty draws/rolls")
	}
}
