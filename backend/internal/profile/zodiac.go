package profile

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// TopicInfo describes one of the canonical news/interest topics.
type TopicInfo struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

// CanonicalTopics lists all supported portal topics in display order.
var CanonicalTopics = []TopicInfo{
	{Slug: "tech", Label: "Технологии"},
	{Slug: "science", Label: "Наука"},
	{Slug: "business", Label: "Экономика"},
	{Slug: "culture", Label: "Культура"},
	{Slug: "games", Label: "Игры"},
	{Slug: "sport", Label: "Спорт"},
	{Slug: "health", Label: "Здоровье"},
	{Slug: "world", Label: "Мир"},
}

var validTopicSet = func() map[string]string {
	m := make(map[string]string, len(CanonicalTopics))
	for _, t := range CanonicalTopics {
		m[t.Slug] = t.Label
	}
	return m
}()

// TopicLabel returns the Russian display name for a topic slug.
func TopicLabel(slug string) string {
	if label, ok := validTopicSet[slug]; ok {
		return label
	}
	return slug
}

// IsValidTopic reports whether slug is a canonical topic.
func IsValidTopic(slug string) bool {
	_, ok := validTopicSet[slug]
	return ok
}

// ZodiacInfo contains Western zodiac metadata for a birth date.
type ZodiacInfo struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Symbol    string `json:"symbol"`
	Element   string `json:"element"`
	DateRange string `json:"dateRange"`
}

// AgeCohort describes the lightweight profile prior bucket.
type AgeCohort struct {
	Key    string             `json:"key"`
	Label  string             `json:"label"`
	Priors map[string]float64 `json:"priors"`
}

// ValidateBirthDate parses YYYY-MM-DD, validates calendar existence, and ensures
// the birth date is not in the future, not before 1900-01-01, and age <= 130.
func ValidateBirthDate(raw string, now time.Time) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, errors.New("укажите дату рождения")
	}
	if len(trimmed) != 10 {
		return time.Time{}, errors.New("используйте формат даты ГГГГ-ММ-ДД")
	}
	dob, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, errors.New("некорректная календарная дата рождения")
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	dobNorm := time.Date(dob.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, time.UTC)

	if dobNorm.After(today) {
		return time.Time{}, errors.New("дата рождения не может быть в будущем")
	}
	if dobNorm.Year() < 1900 {
		return time.Time{}, errors.New("год рождения должен быть не раньше 1900")
	}
	age := CalculateAge(dobNorm, today)
	if age > 130 {
		return time.Time{}, fmt.Errorf("проверьте дату рождения: возраст %d лет выглядит нереалистично", age)
	}
	return dobNorm, nil
}

// CalculateAge computes full calendar years between dob and now, safely handling leap-day births.
func CalculateAge(dob, now time.Time) int {
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}

// CalculateZodiac returns the Western zodiac sign for the given birth date.
func CalculateZodiac(dob time.Time) ZodiacInfo {
	m := int(dob.Month())
	d := dob.Day()

	switch {
	case (m == 12 && d >= 22) || (m == 1 && d <= 19):
		return ZodiacInfo{Slug: "capricorn", Name: "Козерог", Symbol: "♑", Element: "Земля", DateRange: "22 дек — 19 янв"}
	case (m == 1 && d >= 20) || (m == 2 && d <= 18):
		return ZodiacInfo{Slug: "aquarius", Name: "Водолей", Symbol: "♒", Element: "Воздух", DateRange: "20 янв — 18 фев"}
	case (m == 2 && d >= 19) || (m == 3 && d <= 20):
		return ZodiacInfo{Slug: "pisces", Name: "Рыбы", Symbol: "♓", Element: "Вода", DateRange: "19 фев — 20 мар"}
	case (m == 3 && d >= 21) || (m == 4 && d <= 19):
		return ZodiacInfo{Slug: "aries", Name: "Овен", Symbol: "♈", Element: "Огонь", DateRange: "21 мар — 19 апр"}
	case (m == 4 && d >= 20) || (m == 5 && d <= 20):
		return ZodiacInfo{Slug: "taurus", Name: "Телец", Symbol: "♉", Element: "Земля", DateRange: "20 апр — 20 мая"}
	case (m == 5 && d >= 21) || (m == 6 && d <= 20):
		return ZodiacInfo{Slug: "gemini", Name: "Близнецы", Symbol: "♊", Element: "Воздух", DateRange: "21 мая — 20 июн"}
	case (m == 6 && d >= 21) || (m == 7 && d <= 22):
		return ZodiacInfo{Slug: "cancer", Name: "Рак", Symbol: "♋", Element: "Вода", DateRange: "21 июн — 22 июл"}
	case (m == 7 && d >= 23) || (m == 8 && d <= 22):
		return ZodiacInfo{Slug: "leo", Name: "Лев", Symbol: "♌", Element: "Огонь", DateRange: "23 июл — 22 авг"}
	case (m == 8 && d >= 23) || (m == 9 && d <= 22):
		return ZodiacInfo{Slug: "virgo", Name: "Дева", Symbol: "♍", Element: "Земля", DateRange: "23 авг — 22 сен"}
	case (m == 9 && d >= 23) || (m == 10 && d <= 22):
		return ZodiacInfo{Slug: "libra", Name: "Весы", Symbol: "♎", Element: "Воздух", DateRange: "23 сен — 22 окт"}
	case (m == 10 && d >= 23) || (m == 11 && d <= 21):
		return ZodiacInfo{Slug: "scorpio", Name: "Скорпион", Symbol: "♏", Element: "Вода", DateRange: "23 окт — 21 ноя"}
	default:
		return ZodiacInfo{Slug: "sagittarius", Name: "Стрелец", Symbol: "♐", Element: "Огонь", DateRange: "22 ноя — 21 дек"}
	}
}

// DetermineCohort returns a lightweight, transparent topic prior map based on age.
func DetermineCohort(age int) AgeCohort {
	switch {
	case age < 25:
		return AgeCohort{
			Key:   "<25",
			Label: "до 25 лет",
			Priors: map[string]float64{
				"games":   0.45,
				"tech":    0.40,
				"culture": 0.30,
			},
		}
	case age < 40:
		return AgeCohort{
			Key:   "25-39",
			Label: "25–39 лет",
			Priors: map[string]float64{
				"tech":     0.45,
				"business": 0.35,
				"science":  0.30,
			},
		}
	case age < 60:
		return AgeCohort{
			Key:   "40-59",
			Label: "40–59 лет",
			Priors: map[string]float64{
				"business": 0.40,
				"world":    0.35,
				"health":   0.35,
			},
		}
	default:
		return AgeCohort{
			Key:   "60+",
			Label: "60+ лет",
			Priors: map[string]float64{
				"health":  0.45,
				"world":   0.35,
				"culture": 0.30,
			},
		}
	}
}
