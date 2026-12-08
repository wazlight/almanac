package ranking

import (
	"math"
	"testing"
	"time"

	"almanac/internal/news"
	"almanac/internal/profile"
	"almanac/internal/storage"
)

func TestRankArticlesExplainabilityAndSum(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	prof := profile.Profile{
		IsComplete:       true,
		Interests:        []string{"science"},
		CustomKeywords:   []string{"квант"},
		UseProfileCohort: true,
		Cohort:           &profile.AgeCohort{Key: "25-39", Label: "25–39 лет", Priors: map[string]float64{"tech": 0.45}},
	}

	articles := []news.Article{
		{
			ID:           "a1",
			SourceID:     "habr",
			SourceName:   "Habr",
			Lang:         "ru",
			PrimaryTopic: "tech",
			Topics:       []string{"tech"},
			Keywords:     []string{"linux"},
			Title:        "Linux kernel update",
			PublishedAt:  now.Add(-1 * time.Hour).Format(time.RFC3339),
		},
		{
			ID:           "a2",
			SourceID:     "nplus1",
			SourceName:   "N+1",
			Lang:         "ru",
			PrimaryTopic: "science",
			Topics:       []string{"science"},
			Keywords:     []string{"квантовый"},
			Title:        "Квантовый эксперимент в физике",
			PublishedAt:  now.Add(-2 * time.Hour).Format(time.RFC3339),
		},
	}

	wt := NewWeightTable()
	ranked := RankArticles(articles, prof, wt, map[string]string{}, map[string]int{"a2": 2, "a1": 1}, now)

	if ranked[0].ID != "a2" {
		t.Fatalf("expected science+keyword article a2 to rank first, got %s", ranked[0].ID)
	}
	if ranked[0].RankDelta != 1 {
		t.Fatalf("expected rank delta +1 for a2, got %d", ranked[0].RankDelta)
	}

	// Verify factor deltas sum identically to reported Score.
	for _, r := range ranked {
		sum := 0.0
		for _, f := range r.Factors {
			sum += f.Delta
		}
		if math.Abs(round2(sum)-r.Score) > 0.001 {
			t.Fatalf("article %s factor sum %.2f != score %.2f", r.ID, sum, r.Score)
		}
	}
}

func TestAdaptationPersistenceToggleAndReset(t *testing.T) {
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	profSvc := profile.NewService(db)
	_, _, err = profSvc.Save(profile.UpdateInput{
		DisplayName:   "Алекс",
		BirthDate:     "1996-05-10",
		Interests:     []string{"tech"},
		PreferredLang: "all",
	})
	if err != nil {
		t.Fatalf("save profile: %v", err)
	}

	fetcher := news.NewFetcher(db)
	_ = fetcher.EnsureSeeded()

	nowStr := time.Now().UTC().Format(time.RFC3339)
	_, err = db.Exec(`
		INSERT INTO news_articles (id, source_id, source_name, lang, primary_topic, topics_json, keywords_json, title, summary, url, published_at, fetched_at)
		VALUES ('art1', 'habr', 'Habr', 'ru', 'tech', '["tech"]', '["golang","sqlite"]', 'Go & SQLite', 'Summary', 'https://habr.com/1', ?, ?)
	`, nowStr, nowStr)
	if err != nil {
		t.Fatalf("insert article: %v", err)
	}

	svc := NewService(db, profSvc, fetcher)
	if _, err := svc.ApplyFeedback("art1", "like"); err != nil {
		t.Fatalf("apply like: %v", err)
	}

	insp, err := svc.GetInspector()
	if err != nil {
		t.Fatalf("get inspector: %v", err)
	}
	if insp.TotalLikes != 1 || !insp.HasAdaptation || len(insp.Weights) == 0 {
		t.Fatalf("expected active adaptation weights, got %+v", insp)
	}

	// Toggling same signal off reverses exact delta.
	if _, err := svc.ApplyFeedback("art1", "like"); err != nil {
		t.Fatalf("toggle off like: %v", err)
	}
	insp2, _ := svc.GetInspector()
	if insp2.TotalLikes != 0 || len(insp2.Weights) != 0 {
		t.Fatalf("expected weights restored to zero on toggle off, got %+v", insp2)
	}

	// Apply dislike then reset.
	if _, err := svc.ApplyFeedback("art1", "dislike"); err != nil {
		t.Fatalf("apply dislike: %v", err)
	}
	if _, err := svc.ResetAdaptation(); err != nil {
		t.Fatalf("reset adaptation: %v", err)
	}
	insp3, _ := svc.GetInspector()
	if insp3.TotalDislikes != 0 || insp3.HasAdaptation || len(insp3.Weights) != 0 {
		t.Fatalf("expected clean state after reset, got %+v", insp3)
	}
}
