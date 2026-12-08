package news

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"almanac/internal/profile"

	"github.com/mmcdole/gofeed"
	"golang.org/x/sync/errgroup"
)

const (
	maxFeedBytes      = 3 << 20 // 3 MB
	perFeedTimeout    = 8 * time.Second
	maxItemsPerSource = 25
	staleThreshold    = 15 * time.Minute
)

// SourceStatus represents the live availability state of an RSS feed.
type SourceStatus string

const (
	StatusPending     SourceStatus = "pending"
	StatusOK          SourceStatus = "ok"
	StatusStaleCache  SourceStatus = "stale_cache"
	StatusUnavailable SourceStatus = "unavailable"
)

// Source describes a configured RSS/Atom feed and its health diagnostics.
type Source struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	URL           string       `json:"url"`
	Lang          string       `json:"lang"`
	Topic         string       `json:"topic"`
	TopicLabel    string       `json:"topicLabel"`
	IsCustom      bool         `json:"isCustom"`
	Enabled       bool         `json:"enabled"`
	Status        SourceStatus `json:"status"`
	LastError     string       `json:"lastError"`
	LastOKAt      string       `json:"lastOkAt"`
	LastAttemptAt string       `json:"lastAttemptAt"`
	ArticleCount  int          `json:"articleCount"`
}

// Article represents a real RSS/Atom item stored in SQLite.
type Article struct {
	ID           string   `json:"id"`
	SourceID     string   `json:"sourceId"`
	SourceName   string   `json:"sourceName"`
	Lang         string   `json:"lang"`
	PrimaryTopic string   `json:"primaryTopic"`
	Topics       []string `json:"topics"`
	Keywords     []string `json:"keywords"`
	Title        string   `json:"title"`
	Summary      string   `json:"summary"`
	URL          string   `json:"url"`
	PublishedAt  string   `json:"publishedAt"`
	FetchedAt    string   `json:"fetchedAt"`
}

// Fetcher manages RSS/Atom sources, live fetching, caching, and honest error reporting.
type Fetcher struct {
	db                *sql.DB
	httpClient        *http.Client
	now               func() time.Time
	allowPrivateHosts bool

	refreshMu   sync.Mutex
	lastRefresh time.Time
}

// NewFetcher creates a Fetcher and seeds curated RSS sources if missing.
func NewFetcher(db *sql.DB) *Fetcher {
	return &Fetcher{
		db: db,
		httpClient: &http.Client{
			Timeout: perFeedTimeout,
		},
		now: time.Now,
	}
}

// EnsureSeeded inserts curated default RSS sources if they are not already in SQLite.
func (f *Fetcher) EnsureSeeded() error {
	for _, s := range DefaultSources {
		_, err := f.db.Exec(`
			INSERT OR IGNORE INTO news_sources (id, name, url, lang, topic, is_custom, enabled, status)
			VALUES (?, ?, ?, ?, ?, 0, 1, 'pending')
		`, s.ID, s.Name, s.URL, s.Lang, s.Topic)
		if err != nil {
			return fmt.Errorf("seed source %s: %w", s.ID, err)
		}
	}
	return nil
}

// ListSources returns all RSS sources with their cached article count and health state.
func (f *Fetcher) ListSources() ([]Source, error) {
	rows, err := f.db.Query(`
		SELECT s.id, s.name, s.url, s.lang, s.topic, s.is_custom, s.enabled,
		       s.status, s.last_error, s.last_ok_at, s.last_attempt_at,
		       (SELECT COUNT(1) FROM news_articles a WHERE a.source_id = s.id) AS article_count
		FROM news_sources s
		ORDER BY s.is_custom DESC, s.topic ASC, s.lang ASC, s.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list sources: %w", err)
	}
	defer rows.Close()

	out := []Source{}
	for rows.Next() {
		var s Source
		var isCustom, enabled int
		var status string
		if err := rows.Scan(
			&s.ID, &s.Name, &s.URL, &s.Lang, &s.Topic,
			&isCustom, &enabled, &status, &s.LastError, &s.LastOKAt, &s.LastAttemptAt,
			&s.ArticleCount,
		); err != nil {
			return nil, err
		}
		s.IsCustom = isCustom == 1
		s.Enabled = enabled == 1
		s.Status = SourceStatus(status)
		s.TopicLabel = profile.TopicLabel(s.Topic)
		out = append(out, s)
	}
	return out, rows.Err()
}

// SetSourceEnabled toggles whether an RSS source is included in fetches and feed.
func (f *Fetcher) SetSourceEnabled(id string, enabled bool) error {
	val := 0
	if enabled {
		val = 1
	}
	res, err := f.db.Exec(`UPDATE news_sources SET enabled = ? WHERE id = ?`, val, id)
	if err != nil {
		return fmt.Errorf("toggle source: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// AddCustomSource validates and stores a user-added RSS/Atom feed, and immediately performs an initial fetch.
func (f *Fetcher) AddCustomSource(ctx context.Context, name, rawURL, lang, topic string) (Source, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return Source{}, errors.New("укажите название источника")
	}
	if len([]rune(cleanName)) > 60 {
		return Source{}, errors.New("название источника не должно превышать 60 символов")
	}

	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return Source{}, errors.New("укажите корректный HTTP/HTTPS URL RSS-ленты")
	}
	if !f.allowPrivateHosts {
		if err := checkPublicHost(parsed.Hostname()); err != nil {
			return Source{}, err
		}
	}

	cleanLang := strings.ToLower(strings.TrimSpace(lang))
	if cleanLang != "ru" && cleanLang != "en" {
		cleanLang = "ru"
	}
	cleanTopic := strings.ToLower(strings.TrimSpace(topic))
	if !profile.IsValidTopic(cleanTopic) {
		cleanTopic = "tech"
	}

	sum := sha256.Sum256([]byte(parsed.String()))
	id := "custom_" + hex.EncodeToString(sum[:6])

	_, err = f.db.Exec(`
		INSERT INTO news_sources (id, name, url, lang, topic, is_custom, enabled, status)
		VALUES (?, ?, ?, ?, ?, 1, 1, 'pending')
	`, id, cleanName, parsed.String(), cleanLang, cleanTopic)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return Source{}, errors.New("источник с таким URL уже добавлен")
		}
		return Source{}, fmt.Errorf("insert custom source: %w", err)
	}

	src := Source{
		ID:       id,
		Name:     cleanName,
		URL:      parsed.String(),
		Lang:     cleanLang,
		Topic:    cleanTopic,
		IsCustom: true,
		Enabled:  true,
	}
	f.fetchAndPersistSource(ctx, src)

	sources, err := f.ListSources()
	if err != nil {
		return src, nil
	}
	for _, item := range sources {
		if item.ID == id {
			return item, nil
		}
	}
	return src, nil
}

// DeleteCustomSource deletes a user-added RSS source and its cached articles.
func (f *Fetcher) DeleteCustomSource(id string) error {
	var isCustom int
	err := f.db.QueryRow(`SELECT is_custom FROM news_sources WHERE id = ?`, id).Scan(&isCustom)
	if err != nil {
		return err
	}
	if isCustom == 0 {
		return errors.New("встроенный источник можно только отключить, но не удалить")
	}
	_, err = f.db.Exec(`DELETE FROM news_sources WHERE id = ?`, id)
	return err
}

// RefreshIfStale triggers a concurrent RSS refresh if no articles exist or the last refresh is older than 15 minutes.
func (f *Fetcher) RefreshIfStale(ctx context.Context) error {
	var count int
	_ = f.db.QueryRow(`SELECT COUNT(1) FROM news_articles`).Scan(&count)

	f.refreshMu.Lock()
	stale := count == 0 || f.now().Sub(f.lastRefresh) > staleThreshold
	f.refreshMu.Unlock()

	if !stale {
		return nil
	}
	return f.RefreshAll(ctx)
}

// RefreshAll fetches all enabled RSS sources concurrently and updates articles & honest source statuses.
func (f *Fetcher) RefreshAll(ctx context.Context) error {
	f.refreshMu.Lock()
	defer f.refreshMu.Unlock()

	sources, err := f.ListSources()
	if err != nil {
		return err
	}

	enabled := make([]Source, 0, len(sources))
	for _, s := range sources {
		if s.Enabled {
			enabled = append(enabled, s)
		}
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	for _, src := range enabled {
		src := src
		g.Go(func() error {
			f.fetchAndPersistSource(gctx, src)
			return nil
		})
	}
	_ = g.Wait()
	f.lastRefresh = f.now()
	return nil
}

// ListArticles returns cached real articles from enabled sources.
func (f *Fetcher) ListArticles() ([]Article, error) {
	rows, err := f.db.Query(`
		SELECT a.id, a.source_id, a.source_name, a.lang, a.primary_topic,
		       a.topics_json, a.keywords_json, a.title, a.summary, a.url,
		       a.published_at, a.fetched_at
		FROM news_articles a
		JOIN news_sources s ON s.id = a.source_id
		WHERE s.enabled = 1
		ORDER BY a.published_at DESC
		LIMIT 300
	`)
	if err != nil {
		return nil, fmt.Errorf("list articles: %w", err)
	}
	defer rows.Close()

	out := []Article{}
	for rows.Next() {
		var a Article
		var topicsJSON, keywordsJSON string
		if err := rows.Scan(
			&a.ID, &a.SourceID, &a.SourceName, &a.Lang, &a.PrimaryTopic,
			&topicsJSON, &keywordsJSON, &a.Title, &a.Summary, &a.URL,
			&a.PublishedAt, &a.FetchedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(topicsJSON), &a.Topics)
		_ = json.Unmarshal([]byte(keywordsJSON), &a.Keywords)
		if a.Topics == nil {
			a.Topics = []string{a.PrimaryTopic}
		}
		if a.Keywords == nil {
			a.Keywords = []string{}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (f *Fetcher) fetchAndPersistSource(ctx context.Context, src Source) {
	attemptAt := f.now().UTC().Format(time.RFC3339)

	articles, fetchErr := f.fetchOne(ctx, src, attemptAt)
	if fetchErr != nil {
		var cachedCount int
		_ = f.db.QueryRow(`SELECT COUNT(1) FROM news_articles WHERE source_id = ?`, src.ID).Scan(&cachedCount)
		status := StatusUnavailable
		if cachedCount > 0 {
			status = StatusStaleCache
		}
		_, _ = f.db.Exec(`
			UPDATE news_sources
			SET status = ?, last_error = ?, last_attempt_at = ?
			WHERE id = ?
		`, string(status), trimError(fetchErr.Error()), attemptAt, src.ID)
		return
	}

	tx, err := f.db.Begin()
	if err != nil {
		return
	}
	for _, a := range articles {
		topicsJSON, _ := json.Marshal(a.Topics)
		keywordsJSON, _ := json.Marshal(a.Keywords)
		_, err := tx.Exec(`
			INSERT INTO news_articles (
				id, source_id, source_name, lang, primary_topic, topics_json,
				keywords_json, title, summary, url, published_at, fetched_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				title = excluded.title,
				summary = excluded.summary,
				topics_json = excluded.topics_json,
				keywords_json = excluded.keywords_json,
				published_at = excluded.published_at,
				fetched_at = excluded.fetched_at
		`, a.ID, a.SourceID, a.SourceName, a.Lang, a.PrimaryTopic, string(topicsJSON),
			string(keywordsJSON), a.Title, a.Summary, a.URL, a.PublishedAt, a.FetchedAt)
		if err != nil {
			_ = tx.Rollback()
			return
		}
	}

	// Keep database compact by pruning old articles beyond top 40 per source (unless user left feedback).
	_, _ = tx.Exec(`
		DELETE FROM news_articles
		WHERE source_id = ?
		  AND id NOT IN (
		      SELECT id FROM news_articles WHERE source_id = ? ORDER BY published_at DESC LIMIT 40
		  )
		  AND id NOT IN (SELECT article_id FROM news_feedback)
	`, src.ID, src.ID)

	_, _ = tx.Exec(`
		UPDATE news_sources
		SET status = ?, last_error = '', last_ok_at = ?, last_attempt_at = ?
		WHERE id = ?
	`, string(StatusOK), attemptAt, attemptAt, src.ID)

	_ = tx.Commit()
}

func (f *Fetcher) fetchOne(ctx context.Context, src Source, fetchedAt string) ([]Article, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AlmanacRSS/1.0 (+https://github.com/almanac)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.8")

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	limited := io.LimitReader(resp.Body, maxFeedBytes)
	parser := gofeed.NewParser()
	feed, err := parser.Parse(limited)
	if err != nil {
		return nil, fmt.Errorf("не удалось разобрать RSS/Atom: %w", err)
	}
	if feed == nil || len(feed.Items) == 0 {
		return nil, errors.New("лента вернула пустой список записей")
	}

	limit := len(feed.Items)
	if limit > maxItemsPerSource {
		limit = maxItemsPerSource
	}

	out := make([]Article, 0, limit)
	for _, item := range feed.Items[:limit] {
		title := cleanText(item.Title)
		link := strings.TrimSpace(item.Link)
		if title == "" || link == "" {
			continue
		}
		rawDesc := item.Description
		if rawDesc == "" {
			rawDesc = item.Content
		}
		summary := truncateRunes(cleanText(rawDesc), 220)

		pubTime := f.now().UTC()
		if item.PublishedParsed != nil {
			pubTime = item.PublishedParsed.UTC()
		} else if item.UpdatedParsed != nil {
			pubTime = item.UpdatedParsed.UTC()
		}
		// Clamp slight future clock skew in RSS feeds.
		if pubTime.After(f.now().UTC().Add(10 * time.Minute)) {
			pubTime = f.now().UTC()
		}

		topics := inferTopics(src.Topic, title+" "+summary)
		keywords := extractKeywords(title + " " + summary)
		idSum := sha256.Sum256([]byte(src.ID + "|" + link))

		out = append(out, Article{
			ID:           hex.EncodeToString(idSum[:10]),
			SourceID:     src.ID,
			SourceName:   src.Name,
			Lang:         src.Lang,
			PrimaryTopic: src.Topic,
			Topics:       topics,
			Keywords:     keywords,
			Title:        title,
			Summary:      summary,
			URL:          link,
			PublishedAt:  pubTime.Format(time.RFC3339),
			FetchedAt:    fetchedAt,
		})
	}
	if len(out) == 0 {
		return nil, errors.New("в ленте не найдено валидных материалов с заголовком и ссылкой")
	}
	return out, nil
}

func checkPublicHost(host string) error {
	lower := strings.ToLower(strings.TrimSpace(host))
	if lower == "" || lower == "localhost" || strings.HasSuffix(lower, ".local") || strings.HasSuffix(lower, ".internal") {
		return errors.New("локальные адреса для RSS-источников запрещены")
	}
	if ip := net.ParseIP(lower); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			return errors.New("приватные и loopback IP-адреса для RSS-источников запрещены")
		}
	}
	return nil
}

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)
var multiSpaceRe = regexp.MustCompile(`\s+`)

func cleanText(raw string) string {
	unescaped := html.UnescapeString(raw)
	stripped := htmlTagRe.ReplaceAllString(unescaped, " ")
	unescaped2 := html.UnescapeString(stripped)
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(unescaped2, " "))
}

func truncateRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	cut := strings.TrimSpace(string(runes[:maxLen]))
	if idx := strings.LastIndex(cut, " "); idx > maxLen/2 {
		cut = cut[:idx]
	}
	return cut + "…"
}

func trimError(msg string) string {
	runes := []rune(strings.TrimSpace(msg))
	if len(runes) <= 180 {
		return string(runes)
	}
	return string(runes[:180]) + "…"
}

var topicLexicon = map[string][]string{
	"tech":     {"ai", "llm", "gpt", "software", "code", "linux", "apple", "google", "chip", "gpu", "cloud", "api", "ии", "нейросет", "код", "программ", "алгоритм", "разработ", "смартфон", "процессор"},
	"science":  {"space", "nasa", "quantum", "biology", "physics", "study", "research", "galaxy", "космос", "учен", "исследован", "физик", "биолог", "астроном", "климат", "ген"},
	"business": {"market", "stock", "economy", "startup", "bank", "revenue", "inflation", "рынок", "эконом", "бизнес", "стартап", "банк", "акци", "инвест", "рубл", "доллар"},
	"culture":  {"film", "movie", "cinema", "music", "book", "art", "theater", "museum", "кино", "фильм", "музык", "книг", "театр", "выставк", "искусств", "сериал"},
	"games":    {"game", "gaming", "xbox", "playstation", "nintendo", "steam", "rpg", "игр", "гейм", "консол", "релиз"},
	"sport":    {"football", "soccer", "nba", "nhl", "tennis", "match", "championship", "футбол", "хоккей", "матч", "турнир", "лиг", "чемпион", "спорт"},
	"health":   {"health", "sleep", "diet", "medicine", "brain", "exercise", "здоров", "сон", "питан", "медиц", "трениров", "психолог", "привыч"},
	"world":    {"summit", "treaty", "election", "diplomacy", "parliament", "саммит", "переговор", "выбор", "правительств", "международ"},
}

func inferTopics(primary, text string) []string {
	lower := strings.ToLower(text)
	seen := map[string]bool{primary: true}
	topics := []string{primary}

	// Deterministic topic iteration order.
	for _, t := range profile.CanonicalTopics {
		if seen[t.Slug] {
			continue
		}
		for _, kw := range topicLexicon[t.Slug] {
			if strings.Contains(lower, kw) {
				seen[t.Slug] = true
				topics = append(topics, t.Slug)
				break
			}
		}
		if len(topics) >= 3 {
			break
		}
	}
	return topics
}

var stopWords = map[string]bool{
	// Russian
	"что": true, "как": true, "это": true, "для": true, "или": true, "при": true, "без": true, "под": true,
	"над": true, "про": true, "его": true, "она": true, "они": true, "этот": true, "этого": true, "было": true,
	"будет": true, "быть": true, "после": true, "через": true, "между": true, "очень": true, "более": true,
	"также": true, "чтобы": true, "почему": true, "когда": true, "если": true, "можно": true, "нужно": true,
	"новые": true, "новый": true, "новая": true, "новое": true, "года": true, "году": true, "россии": true,
	// English
	"the": true, "and": true, "for": true, "that": true, "with": true, "from": true, "this": true, "have": true,
	"will": true, "are": true, "was": true, "were": true, "been": true, "into": true, "over": true, "about": true,
	"after": true, "more": true, "than": true, "what": true, "when": true, "where": true, "which": true, "your": true,
	"their": true, "they": true, "says": true, "said": true, "new": true, "how": true, "why": true, "you": true,
}

func extractKeywords(text string) []string {
	lower := strings.ToLower(text)
	tokens := strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	counts := make(map[string]int)
	order := make([]string, 0, 16)
	for _, tok := range tokens {
		runes := []rune(tok)
		if len(runes) < 4 || len(runes) > 24 || stopWords[tok] {
			continue
		}
		if counts[tok] == 0 {
			order = append(order, tok)
		}
		counts[tok]++
	}

	sort.SliceStable(order, func(i, j int) bool {
		return counts[order[i]] > counts[order[j]]
	})
	if len(order) > 5 {
		order = order[:5]
	}
	return order
}
