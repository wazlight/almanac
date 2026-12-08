package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"almanac/internal/entertainment"
	"almanac/internal/habits"
	"almanac/internal/llm"
	"almanac/internal/news"
	"almanac/internal/profile"
	"almanac/internal/ranking"
	"almanac/internal/webui"
)

// Server wires all domain services into an HTTP handler.
type Server struct {
	db            *sql.DB
	profile       *profile.Service
	habits        *habits.Service
	entertainment *entertainment.Service
	news          *news.Fetcher
	ranking       *ranking.Service
	llm           *llm.Client
	handler       http.Handler
}

// NewServer constructs the REST API router + embedded SPA static handler.
func NewServer(
	db *sql.DB,
	prof *profile.Service,
	hab *habits.Service,
	ent *entertainment.Service,
	nf *news.Fetcher,
	rnk *ranking.Service,
	llmClient *llm.Client,
) *Server {
	s := &Server{
		db:            db,
		profile:       prof,
		habits:        hab,
		entertainment: ent,
		news:          nf,
		ranking:       rnk,
		llm:           llmClient,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)

	// Profile
	mux.HandleFunc("GET /api/profile", s.handleGetProfile)
	mux.HandleFunc("PUT /api/profile", s.handlePutProfile)
	mux.HandleFunc("PATCH /api/profile/cohort", s.handlePatchCohort)

	// Habits & Calendar
	mux.HandleFunc("GET /api/habits", s.handleListHabits)
	mux.HandleFunc("POST /api/habits", s.handleCreateHabit)
	mux.HandleFunc("PATCH /api/habits/{id}", s.handleUpdateHabit)
	mux.HandleFunc("DELETE /api/habits/{id}", s.handleDeleteHabit)
	mux.HandleFunc("PUT /api/habits/{id}/check", s.handleCheckHabit)
	mux.HandleFunc("GET /api/habits/{id}/history", s.handleHabitHistory)
	mux.HandleFunc("GET /api/calendar/overview", s.handleCalendarOverview)

	// Entertainment
	mux.HandleFunc("GET /api/entertainment", s.handleGetEntertainment)
	mux.HandleFunc("POST /api/entertainment/tarot/draw", s.handleDrawTarot)
	mux.HandleFunc("POST /api/entertainment/dice/roll", s.handleRollDice)

	// News & Sources
	mux.HandleFunc("GET /api/news", s.handleGetNews)
	mux.HandleFunc("POST /api/news/refresh", s.handleRefreshNews)
	mux.HandleFunc("POST /api/news/feedback", s.handleNewsFeedback)
	mux.HandleFunc("POST /api/news/sources/{id}/mute", s.handleMuteSource)
	mux.HandleFunc("GET /api/news/sources", s.handleListSources)
	mux.HandleFunc("POST /api/news/sources", s.handleAddSource)
	mux.HandleFunc("PATCH /api/news/sources/{id}", s.handleToggleSource)
	mux.HandleFunc("DELETE /api/news/sources/{id}", s.handleDeleteSource)

	// Adaptation Inspector
	mux.HandleFunc("GET /api/adaptation", s.handleGetAdaptation)
	mux.HandleFunc("POST /api/adaptation/reset", s.handleResetAdaptation)

	// Optional BYOK LLM
	mux.HandleFunc("GET /api/llm/config", s.handleGetLLMConfig)
	mux.HandleFunc("PUT /api/llm/config", s.handlePutLLMConfig)
	mux.HandleFunc("POST /api/llm/enhance", s.handleLLMEnhance)

	// System Reset
	mux.HandleFunc("POST /api/system/reset-all", s.handleResetAll)

	// Embedded SPA fallback
	mux.Handle("/", webui.Handler())

	s.handler = withDevCORS(mux)
	return s
}

// Handler returns the root http.Handler.
func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.profile.Get()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handlePutProfile(w http.ResponseWriter, r *http.Request) {
	var in profile.UpdateInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON", nil)
		return
	}
	updated, oldInterests, err := s.profile.Save(in)
	if err != nil {
		var ve *profile.ValidationError
		if errors.As(err, &ve) {
			writeError(w, http.StatusBadRequest, ve.Message, ve.Fields)
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	s.ranking.RecordInterestChange(oldInterests, updated.Interests)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handlePatchCohort(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	updated, err := s.profile.SetUseProfileCohort(body.Enabled)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleListHabits(w http.ResponseWriter, r *http.Request) {
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}
	summary, err := s.habits.ListForDate(dateStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleCreateHabit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title    string `json:"title"`
		Category string `json:"category"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	h, err := s.habits.Create(body.Title, body.Category)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, h)
}

func (s *Server) handleUpdateHabit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID привычки", nil)
		return
	}
	var body struct {
		Title    string `json:"title"`
		Category string `json:"category"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	if err := s.habits.Update(id, body.Title, body.Category); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "привычка не найдена", nil)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDeleteHabit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID привычки", nil)
		return
	}
	if err := s.habits.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "привычка не найдена", nil)
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleCheckHabit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID привычки", nil)
		return
	}
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}
	var body struct {
		Completed bool `json:"completed"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	if err := s.habits.SetCheckIn(id, dateStr, body.Completed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "привычка не найдена", nil)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	summary, err := s.habits.ListForDate(dateStr)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleHabitHistory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID привычки", nil)
		return
	}
	endDate := r.URL.Query().Get("endDate")
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}
	hist, err := s.habits.History(id, endDate, 30)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "привычка не найдена", nil)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, hist)
}

func (s *Server) handleCalendarOverview(w http.ResponseWriter, r *http.Request) {
	monthStr := r.URL.Query().Get("month")
	if monthStr == "" {
		monthStr = time.Now().Format("2006-01")
	}
	days, err := s.habits.MonthOverview(monthStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"month": monthStr,
		"days":  days,
	})
}

func (s *Server) handleGetEntertainment(w http.ResponseWriter, r *http.Request) {
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}
	prof, err := s.profile.Get()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	zodiacSlug := ""
	if prof.Zodiac != nil {
		zodiacSlug = prof.Zodiac.Slug
	}
	bundle, err := s.entertainment.GetDaily(dateStr, zodiacSlug)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, bundle)
}

func (s *Server) handleDrawTarot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Date string `json:"date"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	if body.Date == "" {
		body.Date = time.Now().Format("2006-01-02")
	}
	draw, err := s.entertainment.DrawTarot(body.Date)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, draw)
}

func (s *Server) handleRollDice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Date   string `json:"date"`
		Sides  int    `json:"sides"`
		Prompt string `json:"prompt"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	if body.Date == "" {
		body.Date = time.Now().Format("2006-01-02")
	}
	roll, err := s.entertainment.RollDice(body.Date, body.Sides, body.Prompt)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, roll)
}

func (s *Server) handleGetNews(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	topic := r.URL.Query().Get("topic")
	refreshParam := r.URL.Query().Get("refresh") == "true"

	if refreshParam {
		_ = s.news.RefreshAll(r.Context())
	} else {
		_ = s.news.RefreshIfStale(r.Context())
	}

	feed, err := s.ranking.GetRankedFeed(lang, topic, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	sources, err := s.news.ListSources()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"articles":     feed.Articles,
		"totalCount":   feed.TotalCount,
		"hasRankShift": feed.HasRankShift,
		"sources":      sources,
	})
}

func (s *Server) handleRefreshNews(w http.ResponseWriter, r *http.Request) {
	if err := s.news.RefreshAll(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	lang := r.URL.Query().Get("lang")
	topic := r.URL.Query().Get("topic")
	feed, err := s.ranking.GetRankedFeed(lang, topic, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	sources, _ := s.news.ListSources()
	writeJSON(w, http.StatusOK, map[string]any{
		"articles":     feed.Articles,
		"totalCount":   feed.TotalCount,
		"hasRankShift": feed.HasRankShift,
		"sources":      sources,
	})
}

func (s *Server) handleNewsFeedback(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ArticleID string `json:"articleId"`
		Signal    string `json:"signal"`
		Lang      string `json:"lang"`
		Topic     string `json:"topic"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	ev, err := s.ranking.ApplyFeedback(body.ArticleID, body.Signal)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "новость не найдена", nil)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	feed, err := s.ranking.GetRankedFeed(body.Lang, body.Topic, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"event":        ev,
		"articles":     feed.Articles,
		"totalCount":   feed.TotalCount,
		"hasRankShift": feed.HasRankShift,
	})
}

func (s *Server) handleMuteSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Muted bool   `json:"muted"`
		Lang  string `json:"lang"`
		Topic string `json:"topic"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	ev, err := s.ranking.MuteSource(id, body.Muted)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "источник не найден", nil)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	feed, err := s.ranking.GetRankedFeed(body.Lang, body.Topic, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"event":        ev,
		"articles":     feed.Articles,
		"totalCount":   feed.TotalCount,
		"hasRankShift": feed.HasRankShift,
	})
}

func (s *Server) handleListSources(w http.ResponseWriter, r *http.Request) {
	sources, err := s.news.ListSources()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sources": sources})
}

func (s *Server) handleAddSource(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name  string `json:"name"`
		URL   string `json:"url"`
		Lang  string `json:"lang"`
		Topic string `json:"topic"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	src, err := s.news.AddCustomSource(r.Context(), body.Name, body.URL, body.Lang, body.Topic)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, src)
}

func (s *Server) handleToggleSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	if err := s.news.SetSourceEnabled(id, body.Enabled); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "источник не найден", nil)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	sources, _ := s.news.ListSources()
	writeJSON(w, http.StatusOK, map[string]any{"sources": sources})
}

func (s *Server) handleDeleteSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.news.DeleteCustomSource(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "источник не найден", nil)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	sources, _ := s.news.ListSources()
	writeJSON(w, http.StatusOK, map[string]any{"sources": sources})
}

func (s *Server) handleGetAdaptation(w http.ResponseWriter, r *http.Request) {
	insp, err := s.ranking.GetInspector()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, insp)
}

func (s *Server) handleResetAdaptation(w http.ResponseWriter, r *http.Request) {
	ev, err := s.ranking.ResetAdaptation()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	insp, err := s.ranking.GetInspector()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"event":     ev,
		"inspector": insp,
	})
}

func (s *Server) handleGetLLMConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.llm.GetPublicConfig())
}

func (s *Server) handlePutLLMConfig(w http.ResponseWriter, r *http.Request) {
	var in llm.ConfigInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	cfg, err := s.llm.SaveConfig(in)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handleLLMEnhance(w http.ResponseWriter, r *http.Request) {
	var req llm.EnhanceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON", nil)
		return
	}
	text, err := s.llm.Enhance(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"text": text})
}

func (s *Server) handleResetAll(w http.ResponseWriter, r *http.Request) {
	tables := []string{
		"profile",
		"habits",
		"habit_logs",
		"tarot_draws",
		"dice_rolls",
		"news_feedback",
		"adaptation_weights",
		"adaptation_events",
		"rank_snapshots",
		"llm_config",
	}
	tx, err := s.db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	for _, tbl := range tables {
		if _, err := tx.Exec("DELETE FROM " + tbl); err != nil {
			_ = tx.Rollback()
			writeError(w, http.StatusInternalServerError, err.Error(), nil)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string, fields map[string]string) {
	body := map[string]any{"error": msg}
	if len(fields) > 0 {
		body["fields"] = fields
	}
	writeJSON(w, status, body)
}

func withDevCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
