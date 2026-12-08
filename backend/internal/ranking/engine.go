package ranking

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"almanac/internal/news"
	"almanac/internal/profile"
)

const (
	TopicWeightMin   = -2.50
	TopicWeightMax   = 2.50
	SourceWeightMin  = -2.00
	SourceWeightMax  = 2.00
	KeywordWeightMin = -1.00
	KeywordWeightMax = 1.00

	LikeTopicDelta      = 0.40
	LikeSourceDelta     = 0.35
	LikeKeywordDelta    = 0.20
	DislikeTopicDelta   = -0.45
	DislikeSourceDelta  = -0.40
	DislikeKeywordDelta = -0.20
)

// ScoreFactor explains a single additive contribution to an article's score.
type ScoreFactor struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Delta  float64 `json:"delta"`
	Detail string  `json:"detail"`
}

// RankedArticle pairs a real RSS article with its score, rank, delta, and human explanation.
type RankedArticle struct {
	news.Article
	TopicLabel    string        `json:"topicLabel"`
	Score         float64       `json:"score"`
	Rank          int           `json:"rank"`
	PrevRank      int           `json:"prevRank"`
	RankDelta     int           `json:"rankDelta"`
	UserSignal    string        `json:"userSignal"` // "", "like", "dislike"
	IsSourceMuted bool          `json:"isSourceMuted"`
	PrimaryReason string        `json:"primaryReason"`
	Factors       []ScoreFactor `json:"factors"`
}

// WeightTable holds all learned adaptation weights keyed by target.
type WeightTable struct {
	Topic        map[string]float64
	Source       map[string]float64
	Keyword      map[string]float64
	MutedSources map[string]bool
	Labels       map[string]string // "kind:target" -> human label
}

// NewWeightTable returns an initialized empty WeightTable.
func NewWeightTable() WeightTable {
	return WeightTable{
		Topic:        map[string]float64{},
		Source:       map[string]float64{},
		Keyword:      map[string]float64{},
		MutedSources: map[string]bool{},
		Labels:       map[string]string{},
	}
}

// RankArticles scores, explains, and deterministically orders articles for a user profile.
func RankArticles(
	articles []news.Article,
	prof profile.Profile,
	weights WeightTable,
	feedback map[string]string,
	prevRanks map[string]int,
	now time.Time,
) []RankedArticle {
	interestSet := make(map[string]bool, len(prof.Interests))
	for _, slug := range prof.Interests {
		interestSet[slug] = true
	}

	ranked := make([]RankedArticle, 0, len(articles))
	for _, a := range articles {
		factors := make([]ScoreFactor, 0, 7)

		// 1. Explicit profile interests.
		if interestSet[a.PrimaryTopic] {
			factors = append(factors, ScoreFactor{
				Key:    "interest_primary",
				Label:  "Интерес профиля",
				Delta:  3.00,
				Detail: fmt.Sprintf("Тема «%s» выбрана в профиле", profile.TopicLabel(a.PrimaryTopic)),
			})
		} else {
			for _, sec := range a.Topics {
				if sec != a.PrimaryTopic && interestSet[sec] {
					factors = append(factors, ScoreFactor{
						Key:    "interest_secondary",
						Label:  "Смежный интерес",
						Delta:  1.20,
						Detail: fmt.Sprintf("В тексте затронута тема «%s»", profile.TopicLabel(sec)),
					})
					break
				}
			}
		}

		// 2. Custom keywords from profile.
		if len(prof.CustomKeywords) > 0 {
			haystack := strings.ToLower(a.Title + " " + a.Summary)
			matchedKws := []string{}
			for _, kw := range prof.CustomKeywords {
				if strings.Contains(haystack, kw) {
					matchedKws = append(matchedKws, kw)
				}
			}
			if len(matchedKws) > 0 {
				kwDelta := round2(math.Min(3.00, float64(len(matchedKws))*1.50))
				factors = append(factors, ScoreFactor{
					Key:    "custom_keywords",
					Label:  "Ваши ключевые слова",
					Delta:  kwDelta,
					Detail: fmt.Sprintf("Совпадения: %s", strings.Join(matchedKws, ", ")),
				})
			}
		}

		// 3. Lightweight age-cohort prior (transparent and toggleable).
		if prof.UseProfileCohort && prof.Cohort != nil {
			if prior, ok := prof.Cohort.Priors[a.PrimaryTopic]; ok && prior > 0 {
				factors = append(factors, ScoreFactor{
					Key:    "cohort",
					Label:  "Профиль возраста",
					Delta:  round2(prior),
					Detail: fmt.Sprintf("Лёгкий базовый приоритет для группы %s", prof.Cohort.Label),
				})
			}
		}

		// 4. Freshness decay.
		if pub, err := time.Parse(time.RFC3339, a.PublishedAt); err == nil {
			ageHours := now.Sub(pub).Hours()
			if ageHours < 0 {
				ageHours = 0
			}
			fresh := round2(clamp(1.20*math.Exp(-ageHours/36.0), 0, 1.20))
			if fresh >= 0.05 {
				factors = append(factors, ScoreFactor{
					Key:    "freshness",
					Label:  "Свежесть",
					Delta:  fresh,
					Detail: formatAgeDetail(ageHours),
				})
			}
		}

		// 5. Learned topic adaptation.
		if tw := round2(clamp(weights.Topic[a.PrimaryTopic], TopicWeightMin, TopicWeightMax)); math.Abs(tw) >= 0.01 {
			factors = append(factors, ScoreFactor{
				Key:    "learned_topic",
				Label:  "Адаптация темы",
				Delta:  tw,
				Detail: fmt.Sprintf("Накопленный вес по теме «%s»", profile.TopicLabel(a.PrimaryTopic)),
			})
		}

		// 6. Learned source adaptation or mute.
		isMuted := weights.MutedSources[a.SourceID]
		if isMuted {
			factors = append(factors, ScoreFactor{
				Key:    "muted_source",
				Label:  "Источник скрыт",
				Delta:  -10.00,
				Detail: fmt.Sprintf("Вы скрыли источник %s", a.SourceName),
			})
		} else if sw := round2(clamp(weights.Source[a.SourceID], SourceWeightMin, SourceWeightMax)); math.Abs(sw) >= 0.01 {
			factors = append(factors, ScoreFactor{
				Key:    "learned_source",
				Label:  "Адаптация источника",
				Delta:  sw,
				Detail: fmt.Sprintf("Отношение к источнику %s", a.SourceName),
			})
		}

		// 7. Learned keyword adaptation (top 2 by magnitude).
		type kwMatch struct {
			kw string
			w  float64
		}
		var kwMatches []kwMatch
		for _, kw := range a.Keywords {
			if w := clamp(weights.Keyword[kw], KeywordWeightMin, KeywordWeightMax); math.Abs(w) >= 0.01 {
				kwMatches = append(kwMatches, kwMatch{kw: kw, w: w})
			}
		}
		sort.Slice(kwMatches, func(i, j int) bool {
			ai, aj := math.Abs(kwMatches[i].w), math.Abs(kwMatches[j].w)
			if ai != aj {
				return ai > aj
			}
			return kwMatches[i].kw < kwMatches[j].kw
		})
		if len(kwMatches) > 2 {
			kwMatches = kwMatches[:2]
		}
		if len(kwMatches) > 0 {
			sumKW := 0.0
			names := make([]string, 0, len(kwMatches))
			for _, m := range kwMatches {
				sumKW += m.w
				names = append(names, m.kw)
			}
			sumKW = round2(clamp(sumKW, -1.50, 1.50))
			if math.Abs(sumKW) >= 0.01 {
				factors = append(factors, ScoreFactor{
					Key:    "learned_keyword",
					Label:  "Ключевые слова ленты",
					Delta:  sumKW,
					Detail: fmt.Sprintf("По оценкам для: %s", strings.Join(names, ", ")),
				})
			}
		}

		// 8. Direct feedback on this article.
		sig := feedback[a.ID]
		if sig == "like" {
			factors = append(factors, ScoreFactor{
				Key:    "direct_like",
				Label:  "Ваша отметка",
				Delta:  0.50,
				Detail: "Отмечено как «Интересно»",
			})
		} else if sig == "dislike" {
			factors = append(factors, ScoreFactor{
				Key:    "direct_dislike",
				Label:  "Ваша отметка",
				Delta:  -2.50,
				Detail: "Отмечено как «Не интересно»",
			})
		}

		score := 0.0
		for _, f := range factors {
			score += f.Delta
		}
		score = round2(score)

		ranked = append(ranked, RankedArticle{
			Article:       a,
			TopicLabel:    profile.TopicLabel(a.PrimaryTopic),
			Score:         score,
			UserSignal:    sig,
			IsSourceMuted: isMuted,
			PrimaryReason: buildPrimaryReason(factors, a, prof),
			Factors:       factors,
		})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].Score != ranked[j].Score {
			return ranked[i].Score > ranked[j].Score
		}
		if ranked[i].PublishedAt != ranked[j].PublishedAt {
			return ranked[i].PublishedAt > ranked[j].PublishedAt
		}
		return ranked[i].ID < ranked[j].ID
	})

	for i := range ranked {
		rank := i + 1
		ranked[i].Rank = rank
		if prev, ok := prevRanks[ranked[i].ID]; ok && prev > 0 {
			ranked[i].PrevRank = prev
			ranked[i].RankDelta = prev - rank
		}
	}

	return ranked
}

func buildPrimaryReason(factors []ScoreFactor, a news.Article, prof profile.Profile) string {
	var posParts []string
	var negParts []string

	hasInterest := false
	for _, f := range factors {
		switch f.Key {
		case "interest_primary":
			hasInterest = true
			posParts = append(posParts, fmt.Sprintf("Интерес «%s»", profile.TopicLabel(a.PrimaryTopic)))
		case "interest_secondary":
			hasInterest = true
			posParts = append(posParts, "Смежный интерес")
		case "custom_keywords":
			posParts = append(posParts, "Ваше ключевое слово")
		case "learned_source":
			if f.Delta > 0 {
				posParts = append(posParts, fmt.Sprintf("Лайки %s", a.SourceName))
			} else {
				negParts = append(negParts, fmt.Sprintf("Снижен %s", a.SourceName))
			}
		case "learned_topic":
			if f.Delta > 0 {
				posParts = append(posParts, "Адаптация по теме")
			} else {
				negParts = append(negParts, "Снижена тема")
			}
		case "muted_source":
			negParts = append(negParts, "Источник скрыт")
		case "direct_dislike":
			negParts = append(negParts, "Отмечено «Не интересно»")
		}
	}

	if len(negParts) > 0 && len(posParts) == 0 {
		return strings.Join(negParts, " · ")
	}
	if len(posParts) > 0 {
		if len(posParts) > 2 {
			posParts = posParts[:2]
		}
		return strings.Join(posParts, " · ")
	}
	if prof.UseProfileCohort && prof.Cohort != nil {
		if _, ok := prof.Cohort.Priors[a.PrimaryTopic]; ok {
			return fmt.Sprintf("Профиль (%s) · свежесть", prof.Cohort.Label)
		}
	}
	if !hasInterest {
		return "Свежий материал из открытых лент"
	}
	return "Свежий материал по профилю"
}

func formatAgeDetail(hours float64) string {
	switch {
	case hours < 1:
		return "Опубликовано меньше часа назад"
	case hours < 24:
		return fmt.Sprintf("Опубликовано %.0f ч назад", math.Round(hours))
	default:
		days := math.Round(hours / 24)
		return fmt.Sprintf("Опубликовано %.0f дн назад", days)
	}
}

// FeedbackDeltas returns topic, source, and keyword deltas for a signal ("like" or "dislike").
func FeedbackDeltas(signal string) (topicDelta, sourceDelta, kwDelta float64) {
	if signal == "like" {
		return LikeTopicDelta, LikeSourceDelta, LikeKeywordDelta
	}
	if signal == "dislike" {
		return DislikeTopicDelta, DislikeSourceDelta, DislikeKeywordDelta
	}
	return 0, 0, 0
}

func clamp(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
