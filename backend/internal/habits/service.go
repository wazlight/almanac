package habits

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Habit represents a user habit with computed completion and streak metrics for a chosen date.
type Habit struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Category      string `json:"category"`
	CreatedAt     string `json:"createdAt"`
	Completed     bool   `json:"completed"`
	CurrentStreak int    `json:"currentStreak"`
	BestStreak    int    `json:"bestStreak"`
	Last7Days     []DayCheck `json:"last7Days"`
}

// DayCheck represents completion on a specific YYYY-MM-DD date.
type DayCheck struct {
	Date      string `json:"date"`
	Completed bool   `json:"completed"`
}

// DailySummary aggregates habit completion for a date.
type DailySummary struct {
	Date      string  `json:"date"`
	Total     int     `json:"total"`
	Completed int     `json:"completed"`
	Ratio     float64 `json:"ratio"`
	Habits    []Habit `json:"habits"`
}

// DayOverview summarizes one day in a monthly calendar grid.
type DayOverview struct {
	Date      string  `json:"date"`
	Total     int     `json:"total"`
	Completed int     `json:"completed"`
	Ratio     float64 `json:"ratio"`
}

// HabitHistory contains a habit's 30-day history and streak details.
type HabitHistory struct {
	Habit         Habit      `json:"habit"`
	Days          []DayCheck `json:"days"`
	TotalCheckIns int        `json:"totalCheckIns"`
}

// Service manages habits and date-scoped check-ins in SQLite.
type Service struct {
	db  *sql.DB
	now func() time.Time
}

// NewService creates a habits Service.
func NewService(db *sql.DB) *Service {
	return &Service{db: db, now: time.Now}
}

// ValidateDate checks strict YYYY-MM-DD formatting.
func ValidateDate(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) != 10 {
		return time.Time{}, errors.New("некорректная дата: используйте ГГГГ-ММ-ДД")
	}
	t, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, errors.New("некорректная календарная дата")
	}
	return t, nil
}

// Create inserts a new habit.
func (s *Service) Create(title, category string) (Habit, error) {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		return Habit{}, errors.New("введите название привычки")
	}
	if len([]rune(cleanTitle)) > 80 {
		return Habit{}, errors.New("название привычки не должно превышать 80 символов")
	}
	cleanCat := strings.TrimSpace(category)
	if cleanCat == "" {
		cleanCat = "general"
	}

	nowStr := s.now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`INSERT INTO habits (title, category, created_at, archived) VALUES (?, ?, ?, 0)`, cleanTitle, cleanCat, nowStr)
	if err != nil {
		return Habit{}, fmt.Errorf("create habit: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Habit{}, fmt.Errorf("habit last insert id: %w", err)
	}

	return Habit{
		ID:        id,
		Title:     cleanTitle,
		Category:  cleanCat,
		CreatedAt: nowStr,
		Last7Days: []DayCheck{},
	}, nil
}

// Update renames or re-categorizes a habit.
func (s *Service) Update(id int64, title, category string) error {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		return errors.New("название привычки не может быть пустым")
	}
	if len([]rune(cleanTitle)) > 80 {
		return errors.New("название привычки не должно превышать 80 символов")
	}
	cleanCat := strings.TrimSpace(category)
	if cleanCat == "" {
		cleanCat = "general"
	}
	res, err := s.db.Exec(`UPDATE habits SET title = ?, category = ? WHERE id = ? AND archived = 0`, cleanTitle, cleanCat, id)
	if err != nil {
		return fmt.Errorf("update habit: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a habit and its logs (via ON DELETE CASCADE).
func (s *Service) Delete(id int64) error {
	res, err := s.db.Exec(`DELETE FROM habits WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete habit: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SetCheckIn sets or clears completion for habitID on the exact date (YYYY-MM-DD).
func (s *Service) SetCheckIn(habitID int64, dateStr string, completed bool) error {
	if _, err := ValidateDate(dateStr); err != nil {
		return err
	}
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM habits WHERE id = ? AND archived = 0`, habitID).Scan(&exists); err != nil {
		return fmt.Errorf("check habit existence: %w", err)
	}
	if exists == 0 {
		return sql.ErrNoRows
	}

	if completed {
		_, err := s.db.Exec(`
			INSERT INTO habit_logs (habit_id, date, completed_at)
			VALUES (?, ?, ?)
			ON CONFLICT(habit_id, date) DO UPDATE SET completed_at = excluded.completed_at
		`, habitID, dateStr, s.now().UTC().Format(time.RFC3339))
		if err != nil {
			return fmt.Errorf("set check-in: %w", err)
		}
		return nil
	}

	if _, err := s.db.Exec(`DELETE FROM habit_logs WHERE habit_id = ? AND date = ?`, habitID, dateStr); err != nil {
		return fmt.Errorf("clear check-in: %w", err)
	}
	return nil
}

// ListForDate returns all active habits with completion status, streaks, and 7-day strip relative to dateStr.
func (s *Service) ListForDate(dateStr string) (DailySummary, error) {
	targetDate, err := ValidateDate(dateStr)
	if err != nil {
		return DailySummary{}, err
	}

	rows, err := s.db.Query(`SELECT id, title, category, created_at FROM habits WHERE archived = 0 ORDER BY id ASC`)
	if err != nil {
		return DailySummary{}, fmt.Errorf("list habits: %w", err)
	}
	defer rows.Close()

	var list []Habit
	for rows.Next() {
		var h Habit
		if err := rows.Scan(&h.ID, &h.Title, &h.Category, &h.CreatedAt); err != nil {
			return DailySummary{}, fmt.Errorf("scan habit: %w", err)
		}
		list = append(list, h)
	}
	if err := rows.Err(); err != nil {
		return DailySummary{}, err
	}

	logsByHabit, err := s.loadAllLogs()
	if err != nil {
		return DailySummary{}, err
	}

	completedCount := 0
	for i := range list {
		set := logsByHabit[list[i].ID]
		list[i].Completed = set[dateStr]
		if list[i].Completed {
			completedCount++
		}
		list[i].CurrentStreak, list[i].BestStreak = computeStreaks(set, targetDate)
		list[i].Last7Days = buildDayStrip(set, targetDate, 7)
	}

	if list == nil {
		list = []Habit{}
	}

	ratio := 0.0
	if len(list) > 0 {
		ratio = float64(completedCount) / float64(len(list))
	}

	return DailySummary{
		Date:      dateStr,
		Total:     len(list),
		Completed: completedCount,
		Ratio:     ratio,
		Habits:    list,
	}, nil
}

// History returns a 30-day history and streak details for one habit ending at endDate.
func (s *Service) History(habitID int64, endDateStr string, days int) (HabitHistory, error) {
	endDate, err := ValidateDate(endDateStr)
	if err != nil {
		return HabitHistory{}, err
	}
	if days <= 0 || days > 90 {
		days = 30
	}

	var h Habit
	err = s.db.QueryRow(`SELECT id, title, category, created_at FROM habits WHERE id = ? AND archived = 0`, habitID).
		Scan(&h.ID, &h.Title, &h.Category, &h.CreatedAt)
	if err != nil {
		return HabitHistory{}, err
	}

	rows, err := s.db.Query(`SELECT date FROM habit_logs WHERE habit_id = ?`, habitID)
	if err != nil {
		return HabitHistory{}, fmt.Errorf("query habit history: %w", err)
	}
	defer rows.Close()

	set := make(map[string]bool)
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return HabitHistory{}, err
		}
		set[d] = true
	}

	h.Completed = set[endDateStr]
	h.CurrentStreak, h.BestStreak = computeStreaks(set, endDate)
	h.Last7Days = buildDayStrip(set, endDate, 7)

	return HabitHistory{
		Habit:         h,
		Days:          buildDayStrip(set, endDate, days),
		TotalCheckIns: len(set),
	}, nil
}

// MonthOverview returns completion statistics for every day in YYYY-MM.
func (s *Service) MonthOverview(monthStr string) ([]DayOverview, error) {
	trimmed := strings.TrimSpace(monthStr)
	firstDay, err := time.Parse("2006-01", trimmed)
	if err != nil {
		return nil, errors.New("некорректный месяц: используйте ГГГГ-ММ")
	}

	var totalHabits int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM habits WHERE archived = 0`).Scan(&totalHabits); err != nil {
		return nil, fmt.Errorf("count habits: %w", err)
	}

	nextMonth := firstDay.AddDate(0, 1, 0)
	rows, err := s.db.Query(`
		SELECT l.date, COUNT(1)
		FROM habit_logs l
		JOIN habits h ON h.id = l.habit_id
		WHERE h.archived = 0 AND l.date >= ? AND l.date < ?
		GROUP BY l.date
	`, firstDay.Format("2006-01-02"), nextMonth.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("month overview: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var d string
		var cnt int
		if err := rows.Scan(&d, &cnt); err != nil {
			return nil, err
		}
		counts[d] = cnt
	}

	daysInMonth := nextMonth.AddDate(0, 0, -1).Day()
	out := make([]DayOverview, 0, daysInMonth)
	for day := 1; day <= daysInMonth; day++ {
		dStr := fmt.Sprintf("%s-%02d", trimmed, day)
		c := counts[dStr]
		ratio := 0.0
		if totalHabits > 0 {
			ratio = float64(c) / float64(totalHabits)
			if ratio > 1.0 {
				ratio = 1.0
			}
		}
		out = append(out, DayOverview{
			Date:      dStr,
			Total:     totalHabits,
			Completed: c,
			Ratio:     ratio,
		})
	}
	return out, nil
}

func (s *Service) loadAllLogs() (map[int64]map[string]bool, error) {
	rows, err := s.db.Query(`SELECT habit_id, date FROM habit_logs`)
	if err != nil {
		return nil, fmt.Errorf("load habit logs: %w", err)
	}
	defer rows.Close()

	res := make(map[int64]map[string]bool)
	for rows.Next() {
		var id int64
		var d string
		if err := rows.Scan(&id, &d); err != nil {
			return nil, err
		}
		if res[id] == nil {
			res[id] = make(map[string]bool)
		}
		res[id][d] = true
	}
	return res, rows.Err()
}

func buildDayStrip(set map[string]bool, endDate time.Time, count int) []DayCheck {
	out := make([]DayCheck, 0, count)
	for offset := count - 1; offset >= 0; offset-- {
		d := endDate.AddDate(0, 0, -offset).Format("2006-01-02")
		out = append(out, DayCheck{
			Date:      d,
			Completed: set[d],
		})
	}
	return out
}

func computeStreaks(set map[string]bool, targetDate time.Time) (current int, best int) {
	if len(set) == 0 {
		return 0, 0
	}

	// Current streak counts backward from targetDate (or targetDate-1 if targetDate isn't checked yet).
	cursor := targetDate
	if !set[cursor.Format("2006-01-02")] {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for set[cursor.Format("2006-01-02")] {
		current++
		cursor = cursor.AddDate(0, 0, -1)
	}

	// Best streak across all logged dates.
	for dStr := range set {
		d, err := time.Parse("2006-01-02", dStr)
		if err != nil {
			continue
		}
		prev := d.AddDate(0, 0, -1).Format("2006-01-02")
		if set[prev] {
			continue // only start counting from streak heads
		}
		run := 0
		c := d
		for set[c.Format("2006-01-02")] {
			run++
			c = c.AddDate(0, 0, 1)
		}
		if run > best {
			best = run
		}
	}
	return current, best
}
