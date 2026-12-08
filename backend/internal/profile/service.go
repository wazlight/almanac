package profile

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Profile represents the persisted user profile together with derived age & zodiac.
type Profile struct {
	IsComplete       bool        `json:"isComplete"`
	DisplayName      string      `json:"displayName"`
	BirthDate        string      `json:"birthDate"`
	Age              int         `json:"age"`
	Zodiac           *ZodiacInfo `json:"zodiac"`
	Cohort           *AgeCohort  `json:"cohort"`
	Interests        []string    `json:"interests"`
	CustomKeywords   []string    `json:"customKeywords"`
	PreferredLang    string      `json:"preferredLang"`
	UseProfileCohort bool        `json:"useProfileCohort"`
	UpdatedAt        string      `json:"updatedAt"`
	AvailableTopics  []TopicInfo `json:"availableTopics"`
}

// UpdateInput represents editable profile fields.
type UpdateInput struct {
	DisplayName      string   `json:"displayName"`
	BirthDate        string   `json:"birthDate"`
	Interests        []string `json:"interests"`
	CustomKeywords   []string `json:"customKeywords"`
	PreferredLang    string   `json:"preferredLang"`
	UseProfileCohort *bool    `json:"useProfileCohort,omitempty"`
}

// ValidationError carries field-level Russian validation messages.
type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Service manages the singleton user profile in SQLite.
type Service struct {
	db  *sql.DB
	now func() time.Time
}

// NewService creates a profile Service.
func NewService(db *sql.DB) *Service {
	return &Service{
		db:  db,
		now: time.Now,
	}
}

// Get returns the current profile, or an empty incomplete profile if not yet onboarded.
func (s *Service) Get() (Profile, error) {
	p := Profile{
		Interests:        []string{},
		CustomKeywords:   []string{},
		PreferredLang:    "all",
		UseProfileCohort: true,
		AvailableTopics:  CanonicalTopics,
	}

	var (
		interestsJSON string
		keywordsJSON  string
		useCohort     int
	)
	err := s.db.QueryRow(`
		SELECT display_name, birth_date, interests_json, custom_keywords_json, preferred_lang, use_profile_cohort, updated_at
		FROM profile
		WHERE id = 1
	`).Scan(&p.DisplayName, &p.BirthDate, &interestsJSON, &keywordsJSON, &p.PreferredLang, &useCohort, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return Profile{}, fmt.Errorf("load profile: %w", err)
	}

	_ = json.Unmarshal([]byte(interestsJSON), &p.Interests)
	_ = json.Unmarshal([]byte(keywordsJSON), &p.CustomKeywords)
	if p.Interests == nil {
		p.Interests = []string{}
	}
	if p.CustomKeywords == nil {
		p.CustomKeywords = []string{}
	}
	p.UseProfileCohort = useCohort == 1

	if p.BirthDate != "" {
		if dob, err := ValidateBirthDate(p.BirthDate, s.now()); err == nil {
			age := CalculateAge(dob, s.now())
			z := CalculateZodiac(dob)
			c := DetermineCohort(age)
			p.Age = age
			p.Zodiac = &z
			p.Cohort = &c
			p.IsComplete = true
		}
	}

	return p, nil
}

// Save validates and persists the profile, returning the updated profile and previous interests.
func (s *Service) Save(in UpdateInput) (Profile, []string, error) {
	existing, err := s.Get()
	if err != nil {
		return Profile{}, nil, err
	}

	fields := map[string]string{}
	dob, dobErr := ValidateBirthDate(in.BirthDate, s.now())
	if dobErr != nil {
		fields["birthDate"] = dobErr.Error()
	}

	interests := sanitizeInterests(in.Interests)
	if len(interests) == 0 {
		fields["interests"] = "выберите хотя бы один интерес для подборки новостей"
	}

	lang := strings.ToLower(strings.TrimSpace(in.PreferredLang))
	if lang == "" {
		lang = "all"
	}
	if lang != "all" && lang != "ru" && lang != "en" {
		fields["preferredLang"] = "допустимые значения языка: all, ru, en"
	}

	name := strings.TrimSpace(in.DisplayName)
	if len([]rune(name)) > 48 {
		fields["displayName"] = "имя не должно превышать 48 символов"
	}

	if len(fields) > 0 {
		return Profile{}, nil, &ValidationError{
			Message: "проверьте заполнение полей профиля",
			Fields:  fields,
		}
	}

	keywords := sanitizeKeywords(in.CustomKeywords)
	useCohort := existing.UseProfileCohort
	if in.UseProfileCohort != nil {
		useCohort = *in.UseProfileCohort
	} else if !existing.IsComplete {
		useCohort = true
	}

	interestsJSON, _ := json.Marshal(interests)
	keywordsJSON, _ := json.Marshal(keywords)
	nowStr := s.now().UTC().Format(time.RFC3339)

	useCohortInt := 0
	if useCohort {
		useCohortInt = 1
	}

	_, err = s.db.Exec(`
		INSERT INTO profile (id, display_name, birth_date, interests_json, custom_keywords_json, preferred_lang, use_profile_cohort, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			display_name = excluded.display_name,
			birth_date = excluded.birth_date,
			interests_json = excluded.interests_json,
			custom_keywords_json = excluded.custom_keywords_json,
			preferred_lang = excluded.preferred_lang,
			use_profile_cohort = excluded.use_profile_cohort,
			updated_at = excluded.updated_at
	`, name, dob.Format("2006-01-02"), string(interestsJSON), string(keywordsJSON), lang, useCohortInt, nowStr)
	if err != nil {
		return Profile{}, nil, fmt.Errorf("save profile: %w", err)
	}

	updated, err := s.Get()
	if err != nil {
		return Profile{}, nil, err
	}
	return updated, existing.Interests, nil
}

// SetUseProfileCohort updates only the cohort toggle flag.
func (s *Service) SetUseProfileCohort(enabled bool) (Profile, error) {
	val := 0
	if enabled {
		val = 1
	}
	_, err := s.db.Exec(`UPDATE profile SET use_profile_cohort = ?, updated_at = ? WHERE id = 1`, val, s.now().UTC().Format(time.RFC3339))
	if err != nil {
		return Profile{}, fmt.Errorf("update cohort flag: %w", err)
	}
	return s.Get()
}

func sanitizeInterests(raw []string) []string {
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		slug := strings.ToLower(strings.TrimSpace(item))
		if IsValidTopic(slug) && !seen[slug] {
			seen[slug] = true
			out = append(out, slug)
		}
	}
	return out
}

func sanitizeKeywords(raw []string) []string {
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, 12)
	for _, item := range raw {
		kw := strings.ToLower(strings.TrimSpace(item))
		if len([]rune(kw)) < 2 || len([]rune(kw)) > 32 {
			continue
		}
		if !seen[kw] {
			seen[kw] = true
			out = append(out, kw)
		}
		if len(out) >= 12 {
			break
		}
	}
	return out
}
