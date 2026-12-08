package ranking

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"almanac/internal/news"
	"almanac/internal/profile"
)

// WeightEntry represents one learned weight visible in the Adaptation Inspector.
type WeightEntry struct {
	Kind    string  `json:"kind"`
	Target  string  `json:"target"`
	Label   string  `json:"label"`
	Initial float64 `json:"initial"`
	Current float64 `json:"current"`
	Delta   float64 `json:"delta"`
}

// AdaptationEvent records a user action that changed ranking behavior.
type AdaptationEvent struct {
	ID        int64             `json:"id"`
	EventType string            `json:"eventType"`
	Summary   string            `json:"summary"`
	Details   map[string]string `json:"details"`
	CreatedAt string            `json:"createdAt"`
}

// InspectorData is returned to the UI Adaptation drawer.
type InspectorData struct {
	UseProfileCohort bool              `json:"useProfileCohort"`
	TotalLikes       int               `json:"totalLikes"`
	TotalDislikes    int               `json:"totalDislikes"`
	MutedCount       int               `json:"mutedCount"`
	HasAdaptation    bool              `json:"hasAdaptation"`
	Weights          []WeightEntry   `json:"weights"`
	Events           []AdaptationEvent `json:"events"`
	RulesSummary     []string          `json:"rulesSummary"`
}

// FeedResult returns ranked articles along with metadata for the feed view.
type FeedResult struct {
	Articles     []RankedArticle `json:"articles"`
	TotalCount   int             `json:"totalCount"`
	LastEvent    *AdaptationEvent `json:"lastEvent,omitempty"`
	HasRankShift bool            `json:"hasRankShift"`
}

// Service manages adaptation weights, feedback persistence, snapshots, and explanations.
type Service struct {
	db      *sql.DB
	profile *profile.Service
	fetcher *news.Fetcher
	now     func() time.Time
}

// NewService creates a ranking Service.
func NewService(db *sql.DB, profSvc *profile.Service, fetcher *news.Fetcher) *Service {
	return &Service{
		db:      db,
		profile: profSvc,
		fetcher: fetcher,
		now:     time.Now,
	}
}

// GetRankedFeed scores all articles from enabled sources and filters by lang/topic if specified.
func (s *Service) GetRankedFeed(langFilter, topicFilter string, commitSnapshot bool) (FeedResult, error) {
	prof, err := s.profile.Get()
	if err != nil {
		return FeedResult{}, err
	}
	articles, err := s.fetcher.ListArticles()
	if err != nil {
		return FeedResult{}, err
	}
	weights, err := s.loadWeights()
	if err != nil {
		return FeedResult{}, err
	}
	feedback, err := s.loadFeedback()
	if err != nil {
		return FeedResult{}, err
	}
	prevRanks, err := s.loadSnapshots()
	if err != nil {
		return FeedResult{}, err
	}

	// Filter before ranking when topic/lang is selected so rank numbers reflect the visible feed.
	filtered := make([]news.Article, 0, len(articles))
	for _, a := range articles {
		if langFilter != "" && langFilter != "all" && a.Lang != langFilter {
			continue
		}
		if topicFilter != "" && topicFilter != "all" && a.PrimaryTopic != topicFilter {
			continue
		}
		filtered = append(filtered, a)
	}

	ranked := RankArticles(filtered, prof, weights, feedback, prevRanks, s.now().UTC())
	hasShift := false
	for _, r := range ranked {
		if r.RankDelta != 0 {
			hasShift = true
			break
		}
	}

	if commitSnapshot && len(ranked) > 0 {
		_ = s.saveSnapshots(ranked)
	}

	return FeedResult{
		Articles:     ranked,
		TotalCount:   len(ranked),
		HasRankShift: hasShift,
	}, nil
}

// ApplyFeedback applies, toggles off, or flips "like"/"dislike" on an article and logs what changed.
func (s *Service) ApplyFeedback(articleID, signal string) (AdaptationEvent, error) {
	if signal != "like" && signal != "dislike" {
		return AdaptationEvent{}, errors.New("допустимые сигналы: like или dislike")
	}

	var art news.Article
	var kwJSON string
	err := s.db.QueryRow(`
		SELECT id, source_id, source_name, primary_topic, keywords_json, title
		FROM news_articles
		WHERE id = ?
	`, articleID).Scan(&art.ID, &art.SourceID, &art.SourceName, &art.PrimaryTopic, &kwJSON, &art.Title)
	if err != nil {
		return AdaptationEvent{}, err
	}
	_ = json.Unmarshal([]byte(kwJSON), &art.Keywords)

	// Capture current global snapshot right before mutation so the UI sees crisp rank deltas!
	if allArticles, err := s.fetcher.ListArticles(); err == nil {
		if prof, err := s.profile.Get(); err == nil {
			if weights, err := s.loadWeights(); err == nil {
				if fb, err := s.loadFeedback(); err == nil {
					preRanked := RankArticles(allArticles, prof, weights, fb, nil, s.now().UTC())
					_ = s.saveSnapshots(preRanked)
				}
			}
		}
	}

	var existingSignal string
	err = s.db.QueryRow(`SELECT signal FROM news_feedback WHERE article_id = ?`, articleID).Scan(&existingSignal)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return AdaptationEvent{}, err
	}

	nowStr := s.now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return AdaptationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Reverse previous signal if present.
	tDelta := 0.0
	sDelta := 0.0
	kDelta := 0.0

	if existingSignal != "" {
		ot, os, ok := FeedbackDeltas(existingSignal)
		tDelta -= ot
		sDelta -= os
		kDelta -= ok
	}

	actionLabel := ""
	if existingSignal == signal {
		// Toggle off.
		if _, err := tx.Exec(`DELETE FROM news_feedback WHERE article_id = ?`, articleID); err != nil {
			return AdaptationEvent{}, err
		}
		actionLabel = "Снята оценка"
	} else {
		nt, ns, nk := FeedbackDeltas(signal)
		tDelta += nt
		sDelta += ns
		kDelta += nk
		if _, err := tx.Exec(`
			INSERT INTO news_feedback (article_id, signal, updated_at)
			VALUES (?, ?, ?)
			ON CONFLICT(article_id) DO UPDATE SET signal = excluded.signal, updated_at = excluded.updated_at
		`, articleID, signal, nowStr); err != nil {
			return AdaptationEvent{}, err
		}
		if signal == "like" {
			actionLabel = "Отмечено «Интересно»"
		} else {
			actionLabel = "Отмечено «Не интересно»"
		}
	}

	// Update topic weight.
	topicLabel := profile.TopicLabel(art.PrimaryTopic)
	newTopicW, err := addClampedWeightTx(tx, "topic", art.PrimaryTopic, topicLabel, tDelta, TopicWeightMin, TopicWeightMax, nowStr)
	if err != nil {
		return AdaptationEvent{}, err
	}

	// Update source weight.
	newSourceW, err := addClampedWeightTx(tx, "source", art.SourceID, art.SourceName, sDelta, SourceWeightMin, SourceWeightMax, nowStr)
	if err != nil {
		return AdaptationEvent{}, err
	}

	// Update top 3 keywords.
	kwCount := len(art.Keywords)
	if kwCount > 3 {
		kwCount = 3
	}
	for i := 0; i < kwCount; i++ {
		kw := art.Keywords[i]
		if _, err := addClampedWeightTx(tx, "keyword", kw, kw, kDelta, KeywordWeightMin, KeywordWeightMax, nowStr); err != nil {
			return AdaptationEvent{}, err
		}
	}

	shortTitle := truncateTitle(art.Title, 52)
	summary := fmt.Sprintf("%s: «%s» → %s (%+.2f), %s (%+.2f)",
		actionLabel, shortTitle, art.SourceName, sDelta, topicLabel, tDelta)

	details := map[string]string{
		"source":     fmt.Sprintf("%s → %.2f", art.SourceName, newSourceW),
		"topic":      fmt.Sprintf("%s → %.2f", topicLabel, newTopicW),
		"articleId":  art.ID,
		"signalType": signal,
	}
	ev, err := insertEventTx(tx, "feedback", summary, details, nowStr)
	if err != nil {
		return AdaptationEvent{}, err
	}

	if err := tx.Commit(); err != nil {
		return AdaptationEvent{}, err
	}
	return ev, nil
}

// MuteSource mutes or unmutes a news source in ranking and logs an adaptation event.
func (s *Service) MuteSource(sourceID string, muted bool) (AdaptationEvent, error) {
	var sourceName string
	err := s.db.QueryRow(`SELECT name FROM news_sources WHERE id = ?`, sourceID).Scan(&sourceName)
	if err != nil {
		return AdaptationEvent{}, err
	}

	nowStr := s.now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return AdaptationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	summary := ""
	if muted {
		_, err = tx.Exec(`
			INSERT INTO adaptation_weights (kind, target, label, weight, updated_at)
			VALUES ('muted_source', ?, ?, -10.0, ?)
			ON CONFLICT(kind, target) DO UPDATE SET weight = -10.0, label = excluded.label, updated_at = excluded.updated_at
		`, sourceID, sourceName, nowStr)
		summary = fmt.Sprintf("Источник «%s» скрыт в адаптивном рейтинге (-10.00)", sourceName)
	} else {
		_, err = tx.Exec(`DELETE FROM adaptation_weights WHERE kind = 'muted_source' AND target = ?`, sourceID)
		summary = fmt.Sprintf("Источник «%s» возвращён в обычную ленту", sourceName)
	}
	if err != nil {
		return AdaptationEvent{}, err
	}

	ev, err := insertEventTx(tx, "mute_source", summary, map[string]string{"source": sourceName}, nowStr)
	if err != nil {
		return AdaptationEvent{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdaptationEvent{}, err
	}
	return ev, nil
}

// RecordInterestChange saves a snapshot before the change (when provided) and logs an adaptation event.
func (s *Service) RecordInterestChange(oldInterests, newInterests []string) {
	if slicesEqualUnordered(oldInterests, newInterests) {
		return
	}
	labels := make([]string, 0, len(newInterests))
	for _, slug := range newInterests {
		labels = append(labels, profile.TopicLabel(slug))
	}
	summary := fmt.Sprintf("Обновлены интересы профиля: %s — подбор пересчитан", strings.Join(labels, ", "))
	nowStr := s.now().UTC().Format(time.RFC3339)
	detailsJSON, _ := json.Marshal(map[string]string{
		"interests": strings.Join(labels, ", "),
	})
	_, _ = s.db.Exec(`
		INSERT INTO adaptation_events (event_type, summary, details_json, created_at)
		VALUES ('interest_change', ?, ?, ?)
	`, summary, string(detailsJSON), nowStr)
}

// ResetAdaptation restores all learned weights and feedback to zero while preserving profile & habits.
func (s *Service) ResetAdaptation() (AdaptationEvent, error) {
	// Snapshot current order so UI shows rank shifts back to baseline!
	if allArticles, err := s.fetcher.ListArticles(); err == nil {
		if prof, err := s.profile.Get(); err == nil {
			if weights, err := s.loadWeights(); err == nil {
				if fb, err := s.loadFeedback(); err == nil {
					preRanked := RankArticles(allArticles, prof, weights, fb, nil, s.now().UTC())
					_ = s.saveSnapshots(preRanked)
				}
			}
		}
	}

	nowStr := s.now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return AdaptationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM adaptation_weights`); err != nil {
		return AdaptationEvent{}, err
	}
	if _, err := tx.Exec(`DELETE FROM news_feedback`); err != nil {
		return AdaptationEvent{}, err
	}

	ev, err := insertEventTx(tx, "reset", "Параметры адаптации сброшены к исходным весам (0.00)", map[string]string{}, nowStr)
	if err != nil {
		return AdaptationEvent{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdaptationEvent{}, err
	}
	return ev, nil
}

// GetInspector returns current weights, initial values, event log, and rule summary.
func (s *Service) GetInspector() (InspectorData, error) {
	prof, err := s.profile.Get()
	if err != nil {
		return InspectorData{}, err
	}

	var likes, dislikes int
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM news_feedback WHERE signal = 'like'`).Scan(&likes)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM news_feedback WHERE signal = 'dislike'`).Scan(&dislikes)

	rows, err := s.db.Query(`
		SELECT kind, target, label, weight
		FROM adaptation_weights
		ORDER BY ABS(weight) DESC, kind ASC, target ASC
	`)
	if err != nil {
		return InspectorData{}, fmt.Errorf("load weights inspector: %w", err)
	}
	defer rows.Close()

	weights := []WeightEntry{}
	mutedCount := 0
	for rows.Next() {
		var kind, target, label string
		var w float64
		if err := rows.Scan(&kind, &target, &label, &w); err != nil {
			return InspectorData{}, err
		}
		if kind == "muted_source" {
			mutedCount++
		}
		if label == "" {
			label = target
		}
		weights = append(weights, WeightEntry{
			Kind:    kind,
			Target:  target,
			Label:   label,
			Initial: 0,
			Current: round2(w),
			Delta:   round2(w),
		})
	}

	evRows, err := s.db.Query(`
		SELECT id, event_type, summary, details_json, created_at
		FROM adaptation_events
		ORDER BY id DESC
		LIMIT 30
	`)
	if err != nil {
		return InspectorData{}, fmt.Errorf("load adaptation events: %w", err)
	}
	defer evRows.Close()

	events := []AdaptationEvent{}
	for evRows.Next() {
		var ev AdaptationEvent
		var dJSON string
		if err := evRows.Scan(&ev.ID, &ev.EventType, &ev.Summary, &dJSON, &ev.CreatedAt); err != nil {
			return InspectorData{}, err
		}
		_ = json.Unmarshal([]byte(dJSON), &ev.Details)
		if ev.Details == nil {
			ev.Details = map[string]string{}
		}
		events = append(events, ev)
	}

	return InspectorData{
		UseProfileCohort: prof.UseProfileCohort,
		TotalLikes:       likes,
		TotalDislikes:    dislikes,
		MutedCount:       mutedCount,
		HasAdaptation:    len(weights) > 0 || likes > 0 || dislikes > 0,
		Weights:          weights,
		Events:           events,
		RulesSummary: []string{
			"Интерес профиля: +3.00 (основная тема) или +1.20 (смежная); +1.50 за каждое ключевое слово профиля (до +3.00).",
			"Отметка «Интересно»: +0.40 теме, +0.35 источнику, +0.20 к ключевым словам статьи, +0.50 самой записи.",
			"Отметка «Не интересно»: −0.45 теме, −0.40 источнику, −0.20 к ключевым словам, −2.50 самой записи.",
			"Ограничения весов: тема [−2.50; +2.50], источник [−2.00; +2.00], ключевое слово [−1.00; +1.00].",
		},
	}, nil
}

func (s *Service) loadWeights() (WeightTable, error) {
	wt := NewWeightTable()
	rows, err := s.db.Query(`SELECT kind, target, label, weight FROM adaptation_weights`)
	if err != nil {
		return wt, err
	}
	defer rows.Close()

	for rows.Next() {
		var kind, target, label string
		var w float64
		if err := rows.Scan(&kind, &target, &label, &w); err != nil {
			return wt, err
		}
		wt.Labels[kind+":"+target] = label
		switch kind {
		case "topic":
			wt.Topic[target] = w
		case "source":
			wt.Source[target] = w
		case "keyword":
			wt.Keyword[target] = w
		case "muted_source":
			wt.MutedSources[target] = true
		}
	}
	return wt, rows.Err()
}

func (s *Service) loadFeedback() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT article_id, signal FROM news_feedback`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]string{}
	for rows.Next() {
		var id, sig string
		if err := rows.Scan(&id, &sig); err != nil {
			return nil, err
		}
		out[id] = sig
	}
	return out, rows.Err()
}

func (s *Service) loadSnapshots() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT article_id, rank FROM rank_snapshots`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var id string
		var rank int
		if err := rows.Scan(&id, &rank); err != nil {
			return nil, err
		}
		out[id] = rank
	}
	return out, rows.Err()
}

func (s *Service) saveSnapshots(ranked []RankedArticle) error {
	nowStr := s.now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM rank_snapshots`); err != nil {
		_ = tx.Rollback()
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO rank_snapshots (article_id, rank, score, updated_at) VALUES (?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, r := range ranked {
		if _, err := stmt.Exec(r.ID, r.Rank, r.Score, nowStr); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func addClampedWeightTx(tx *sql.Tx, kind, target, label string, delta, minV, maxV float64, nowStr string) (float64, error) {
	var cur float64
	err := tx.QueryRow(`SELECT weight FROM adaptation_weights WHERE kind = ? AND target = ?`, kind, target).Scan(&cur)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	next := round2(clamp(cur+delta, minV, maxV))
	if math.Abs(next) < 0.01 {
		_, err = tx.Exec(`DELETE FROM adaptation_weights WHERE kind = ? AND target = ?`, kind, target)
		return 0, err
	}
	_, err = tx.Exec(`
		INSERT INTO adaptation_weights (kind, target, label, weight, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(kind, target) DO UPDATE SET weight = excluded.weight, label = excluded.label, updated_at = excluded.updated_at
	`, kind, target, label, next, nowStr)
	return next, err
}

func insertEventTx(tx *sql.Tx, eventType, summary string, details map[string]string, nowStr string) (AdaptationEvent, error) {
	dJSON, _ := json.Marshal(details)
	res, err := tx.Exec(`
		INSERT INTO adaptation_events (event_type, summary, details_json, created_at)
		VALUES (?, ?, ?, ?)
	`, eventType, summary, string(dJSON), nowStr)
	if err != nil {
		return AdaptationEvent{}, err
	}
	id, _ := res.LastInsertId()
	return AdaptationEvent{
		ID:        id,
		EventType: eventType,
		Summary:   summary,
		Details:   details,
		CreatedAt: nowStr,
	}, nil
}

func truncateTitle(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func slicesEqualUnordered(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	ca := append([]string(nil), a...)
	cb := append([]string(nil), b...)
	sort.Strings(ca)
	sort.Strings(cb)
	for i := range ca {
		if ca[i] != cb[i] {
			return false
		}
	}
	return true
}
