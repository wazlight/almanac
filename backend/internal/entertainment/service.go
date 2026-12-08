package entertainment

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"almanac/internal/habits"
)

const (
	DisclaimerText = "Развлечение · не является прогнозом или медицинской/финансовой рекомендацией"
	TarotRuleText  = "Первая карта фиксируется как «Карта дня» для выбранной даты; дополнительно можно вытянуть до 4 карт без повторов."
	DiceRuleText   = "Бросок выполняется по нажатию без ограничений по числу повторов; вся история сохраняется за выбранный день."
	MaxTarotPerDay = 5
)

// HoroscopeView holds the deterministic daily entertainment horoscope for a zodiac sign.
type HoroscopeView struct {
	ZodiacSlug  string `json:"zodiacSlug"`
	Summary     string `json:"summary"`
	Guidance    string `json:"guidance"`
	FocusArea   string `json:"focusArea"`
	Rhythm      string `json:"rhythm"`
	LuckyNumber int    `json:"luckyNumber"`
}

// TarotDrawView represents a persisted Tarot draw for a specific date.
type TarotDrawView struct {
	ID          int64        `json:"id"`
	Date        string       `json:"date"`
	DrawOrder   int          `json:"drawOrder"`
	IsPrimary   bool         `json:"isPrimary"`
	Reversed    bool         `json:"reversed"`
	Orientation string       `json:"orientation"`
	ActiveText  string       `json:"activeText"`
	DrawnAt     string       `json:"drawnAt"`
	Card        TarotCardDef `json:"card"`
}

// DiceRollView represents a persisted dice roll for a specific date.
type DiceRollView struct {
	ID       int64  `json:"id"`
	Date     string `json:"date"`
	Sides    int    `json:"sides"`
	Value    int    `json:"value"`
	Prompt   string `json:"prompt"`
	Note     string `json:"note"`
	RolledAt string `json:"rolledAt"`
}

// DailyBundle aggregates all entertainment widgets for a selected date.
type DailyBundle struct {
	Date       string          `json:"date"`
	Disclaimer string          `json:"disclaimer"`
	Intention  DailyIntention  `json:"intention"`
	Horoscope  *HoroscopeView  `json:"horoscope"`
	TarotRule  string          `json:"tarotRule"`
	TarotDraws []TarotDrawView `json:"tarotDraws"`
	TarotLimit int             `json:"tarotLimit"`
	DiceRule   string          `json:"diceRule"`
	DiceRolls  []DiceRollView  `json:"diceRolls"`
}

// Service manages deterministic daily horoscope/intention and action-gated Tarot & Dice.
type Service struct {
	db  *sql.DB
	now func() time.Time
}

// NewService creates an entertainment Service.
func NewService(db *sql.DB) *Service {
	return &Service{db: db, now: time.Now}
}

// GetDaily returns intention, deterministic horoscope, and persisted Tarot/Dice actions for dateStr.
func (s *Service) GetDaily(dateStr, zodiacSlug string) (DailyBundle, error) {
	if _, err := habits.ValidateDate(dateStr); err != nil {
		return DailyBundle{}, err
	}

	intention := buildIntention(dateStr)
	var horoscope *HoroscopeView
	if zodiacSlug != "" {
		h := buildHoroscope(dateStr, zodiacSlug)
		horoscope = &h
	}

	tarotDraws, err := s.listTarot(dateStr)
	if err != nil {
		return DailyBundle{}, err
	}
	diceRolls, err := s.listDice(dateStr)
	if err != nil {
		return DailyBundle{}, err
	}

	return DailyBundle{
		Date:       dateStr,
		Disclaimer: DisclaimerText,
		Intention:  intention,
		Horoscope:  horoscope,
		TarotRule:  TarotRuleText,
		TarotDraws: tarotDraws,
		TarotLimit: MaxTarotPerDay,
		DiceRule:   DiceRuleText,
		DiceRolls:  diceRolls,
	}, nil
}

// DrawTarot draws one non-repeating Major Arcana card for dateStr and persists it.
func (s *Service) DrawTarot(dateStr string) (TarotDrawView, error) {
	if _, err := habits.ValidateDate(dateStr); err != nil {
		return TarotDrawView{}, err
	}

	existing, err := s.listTarot(dateStr)
	if err != nil {
		return TarotDrawView{}, err
	}
	if len(existing) >= MaxTarotPerDay {
		return TarotDrawView{}, fmt.Errorf("достигнут дневной лимит расклада (%d карт) для %s", MaxTarotPerDay, dateStr)
	}

	used := make(map[int]bool, len(existing))
	for _, d := range existing {
		used[d.Card.Index] = true
	}

	candidates := make([]int, 0, len(MajorArcana)-len(used))
	for _, card := range MajorArcana {
		if !used[card.Index] {
			candidates = append(candidates, card.Index)
		}
	}
	if len(candidates) == 0 {
		return TarotDrawView{}, errors.New("все карты колоды уже вытянуты на этот день")
	}

	pickPos, err := cryptoIntN(len(candidates))
	if err != nil {
		return TarotDrawView{}, fmt.Errorf("random card: %w", err)
	}
	cardIndex := candidates[pickPos]

	revBit, err := cryptoIntN(4) // 25% reversed probability
	if err != nil {
		return TarotDrawView{}, fmt.Errorf("random orientation: %w", err)
	}
	reversed := revBit == 0
	revInt := 0
	if reversed {
		revInt = 1
	}

	order := len(existing) + 1
	nowStr := s.now().UTC().Format(time.RFC3339)

	res, err := s.db.Exec(`
		INSERT INTO tarot_draws (date, card_index, reversed, draw_order, drawn_at)
		VALUES (?, ?, ?, ?, ?)
	`, dateStr, cardIndex, revInt, order, nowStr)
	if err != nil {
		return TarotDrawView{}, fmt.Errorf("save tarot draw: %w", err)
	}
	id, _ := res.LastInsertId()

	return toTarotDrawView(id, dateStr, cardIndex, reversed, order, nowStr), nil
}

// RollDice rolls a fair d6 or d20 die on user request and appends it to dateStr history.
func (s *Service) RollDice(dateStr string, sides int, prompt string) (DiceRollView, error) {
	if _, err := habits.ValidateDate(dateStr); err != nil {
		return DiceRollView{}, err
	}
	if sides != 6 && sides != 20 {
		sides = 6
	}
	cleanPrompt := strings.TrimSpace(prompt)
	if len([]rune(cleanPrompt)) > 80 {
		return DiceRollView{}, errors.New("вопрос для броска не должен превышать 80 символов")
	}

	n, err := cryptoIntN(sides)
	if err != nil {
		return DiceRollView{}, fmt.Errorf("roll dice: %w", err)
	}
	value := n + 1
	nowStr := s.now().UTC().Format(time.RFC3339)

	res, err := s.db.Exec(`
		INSERT INTO dice_rolls (date, sides, value, prompt, rolled_at)
		VALUES (?, ?, ?, ?, ?)
	`, dateStr, sides, value, cleanPrompt, nowStr)
	if err != nil {
		return DiceRollView{}, fmt.Errorf("save dice roll: %w", err)
	}
	id, _ := res.LastInsertId()

	return DiceRollView{
		ID:       id,
		Date:     dateStr,
		Sides:    sides,
		Value:    value,
		Prompt:   cleanPrompt,
		Note:     diceNote(sides, value),
		RolledAt: nowStr,
	}, nil
}

func (s *Service) listTarot(dateStr string) ([]TarotDrawView, error) {
	rows, err := s.db.Query(`
		SELECT id, card_index, reversed, draw_order, drawn_at
		FROM tarot_draws
		WHERE date = ?
		ORDER BY draw_order ASC
	`, dateStr)
	if err != nil {
		return nil, fmt.Errorf("list tarot draws: %w", err)
	}
	defer rows.Close()

	out := []TarotDrawView{}
	for rows.Next() {
		var id int64
		var cardIdx, revInt, order int
		var drawnAt string
		if err := rows.Scan(&id, &cardIdx, &revInt, &order, &drawnAt); err != nil {
			return nil, err
		}
		out = append(out, toTarotDrawView(id, dateStr, cardIdx, revInt == 1, order, drawnAt))
	}
	return out, rows.Err()
}

func (s *Service) listDice(dateStr string) ([]DiceRollView, error) {
	rows, err := s.db.Query(`
		SELECT id, sides, value, prompt, rolled_at
		FROM dice_rolls
		WHERE date = ?
		ORDER BY id DESC
		LIMIT 20
	`, dateStr)
	if err != nil {
		return nil, fmt.Errorf("list dice rolls: %w", err)
	}
	defer rows.Close()

	out := []DiceRollView{}
	for rows.Next() {
		var r DiceRollView
		r.Date = dateStr
		if err := rows.Scan(&r.ID, &r.Sides, &r.Value, &r.Prompt, &r.RolledAt); err != nil {
			return nil, err
		}
		r.Note = diceNote(r.Sides, r.Value)
		out = append(out, r)
	}
	return out, rows.Err()
}

func toTarotDrawView(id int64, dateStr string, cardIndex int, reversed bool, order int, drawnAt string) TarotDrawView {
	if cardIndex < 0 || cardIndex >= len(MajorArcana) {
		cardIndex = 0
	}
	card := MajorArcana[cardIndex]
	orientation := "Прямое положение"
	activeText := card.UprightMeaning
	if reversed {
		orientation = "Перевёрнутое положение"
		activeText = card.ReversedMeaning
	}
	return TarotDrawView{
		ID:          id,
		Date:        dateStr,
		DrawOrder:   order,
		IsPrimary:   order == 1,
		Reversed:    reversed,
		Orientation: orientation,
		ActiveText:  activeText,
		DrawnAt:     drawnAt,
		Card:        card,
	}
}

func diceNote(sides, value int) string {
	if sides == 6 {
		if note, ok := d6Cues[value]; ok {
			return note
		}
	}
	switch {
	case value == 20:
		return "Редкий максимум — смело беритесь за интересный вызов."
	case value >= 15:
		return "Высокий бросок — хороший момент для решительного шага."
	case value >= 8:
		return "Ровный результат — двигайтесь спокойным рабочим темпом."
	default:
		return "Невысокое число — лучше снизить ставки и перепроверить детали."
	}
}

func buildIntention(dateStr string) DailyIntention {
	sum := sha256.Sum256([]byte("intention:" + dateStr))
	idx := int(binary.BigEndian.Uint32(sum[:4])) % len(dailyIntentions)
	return dailyIntentions[idx]
}

func buildHoroscope(dateStr, zodiacSlug string) HoroscopeView {
	sum := sha256.Sum256([]byte("horoscope:" + dateStr + ":" + zodiacSlug))
	a := int(binary.BigEndian.Uint32(sum[0:4]))
	b := int(binary.BigEndian.Uint32(sum[4:8]))
	c := int(binary.BigEndian.Uint32(sum[8:12]))
	d := int(binary.BigEndian.Uint32(sum[12:16]))

	nuance := signNuances[zodiacSlug]
	if nuance == "" {
		nuance = "Сохраняйте ясный фокус и выбирайте посильный темп."
	}

	return HoroscopeView{
		ZodiacSlug:  zodiacSlug,
		Summary:     horoscopeThemes[a%len(horoscopeThemes)],
		Guidance:    nuance,
		FocusArea:   horoscopeFocusAreas[b%len(horoscopeFocusAreas)],
		Rhythm:      horoscopeRhythms[c%len(horoscopeRhythms)],
		LuckyNumber: (d % 9) + 1,
	}
}

func cryptoIntN(max int) (int, error) {
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(nBig.Int64()), nil
}
