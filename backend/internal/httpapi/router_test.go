package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"almanac/internal/entertainment"
	"almanac/internal/habits"
	"almanac/internal/llm"
	"almanac/internal/news"
	"almanac/internal/profile"
	"almanac/internal/ranking"
	"almanac/internal/storage"
)

func setupTestApp(t *testing.T, dbPath string) (*Server, func()) {
	t.Helper()
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	prof := profile.NewService(db)
	hab := habits.NewService(db)
	ent := entertainment.NewService(db)
	nf := news.NewFetcher(db)
	_ = nf.EnsureSeeded()
	rnk := ranking.NewService(db, prof, nf)
	lc := llm.NewClient(db)

	srv := NewServer(db, prof, hab, ent, nf, rnk, lc)
	return srv, func() { _ = db.Close() }
}

func doReq(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEndToEndFlowAndSQLiteReopenPersistence(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "almanac.db")
	srv, closeDB := setupTestApp(t, dbPath)

	// 1. Invalid future birth date rejected.
	badProf := doReq(t, srv.Handler(), "PUT", "/api/profile", map[string]any{
		"displayName": "Иван",
		"birthDate":   "2035-01-01",
		"interests":   []string{"tech"},
	})
	if badProf.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for future birthDate, got %d", badProf.Code)
	}

	// 2. Valid profile saved.
	okProf := doReq(t, srv.Handler(), "PUT", "/api/profile", map[string]any{
		"displayName":   "Иван",
		"birthDate":     "1996-12-08",
		"interests":     []string{"tech", "science"},
		"preferredLang": "all",
	})
	if okProf.Code != http.StatusOK {
		t.Fatalf("expected 200 saving profile, got %d: %s", okProf.Code, okProf.Body.String())
	}

	// 3. Create habit & check on 2026-12-08.
	ch := doReq(t, srv.Handler(), "POST", "/api/habits", map[string]any{
		"title":    "Бег 5 км",
		"category": "health",
	})
	if ch.Code != http.StatusCreated {
		t.Fatalf("expected 201 create habit, got %d", ch.Code)
	}
	var createdHabit habits.Habit
	_ = json.Unmarshal(ch.Body.Bytes(), &createdHabit)

	chk := doReq(t, srv.Handler(), "PUT", "/api/habits/1/check?date=2026-12-08", map[string]any{"completed": true})
	if chk.Code != http.StatusOK {
		t.Fatalf("expected 200 check habit, got %d", chk.Code)
	}

	// 4. Draw Tarot & Roll Dice on 2026-12-08.
	td := doReq(t, srv.Handler(), "POST", "/api/entertainment/tarot/draw", map[string]any{"date": "2026-12-08"})
	if td.Code != http.StatusCreated {
		t.Fatalf("expected 201 tarot draw, got %d", td.Code)
	}
	dr := doReq(t, srv.Handler(), "POST", "/api/entertainment/dice/roll", map[string]any{"date": "2026-12-08", "sides": 6, "prompt": "Старт"})
	if dr.Code != http.StatusCreated {
		t.Fatalf("expected 201 dice roll, got %d", dr.Code)
	}

	// 5. Reopen DB in a fresh Server instance to confirm restart persistence!
	closeDB()
	srv2, closeDB2 := setupTestApp(t, dbPath)
	defer closeDB2()

	p2 := doReq(t, srv2.Handler(), "GET", "/api/profile", nil)
	var profResp profile.Profile
	_ = json.Unmarshal(p2.Body.Bytes(), &profResp)
	if !profResp.IsComplete || profResp.Zodiac == nil || profResp.Zodiac.Slug != "sagittarius" {
		t.Fatalf("expected persisted Sagittarius profile after reopen, got %+v", profResp)
	}

	h2 := doReq(t, srv2.Handler(), "GET", "/api/habits?date=2026-12-08", nil)
	var habResp habits.DailySummary
	_ = json.Unmarshal(h2.Body.Bytes(), &habResp)
	if habResp.Completed != 1 || len(habResp.Habits) != 1 || habResp.Habits[0].Title != "Бег 5 км" {
		t.Fatalf("expected persisted habit check-in after reopen, got %+v", habResp)
	}

	e2 := doReq(t, srv2.Handler(), "GET", "/api/entertainment?date=2026-12-08", nil)
	var entResp entertainment.DailyBundle
	_ = json.Unmarshal(e2.Body.Bytes(), &entResp)
	if len(entResp.TarotDraws) != 1 || len(entResp.DiceRolls) != 1 {
		t.Fatalf("expected persisted tarot & dice after reopen, got %+v", entResp)
	}
}
