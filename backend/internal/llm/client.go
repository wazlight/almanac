package llm

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://openrouter.ai/api/v1"
	DefaultModel   = "google/gemini-2.0-flash-exp:free"
)

// PublicConfig exposes BYOK LLM configuration with a masked API key.
type PublicConfig struct {
	Configured bool   `json:"configured"`
	Source     string `json:"source"` // "none", "env", "db"
	BaseURL    string `json:"baseUrl"`
	Model      string `json:"model"`
	MaskedKey  string `json:"maskedKey"`
}

// ConfigInput updates BYOK LLM settings stored in SQLite.
type ConfigInput struct {
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
	APIKey  string `json:"apiKey"`
}

// EnhanceRequest asks for a calm AI reflection note for horoscope or Tarot.
type EnhanceRequest struct {
	Kind      string `json:"kind"` // "horoscope" or "tarot"
	Date      string `json:"date"`
	Zodiac    string `json:"zodiac"`
	BaseText  string `json:"baseText"`
	CardTitle string `json:"cardTitle,omitempty"`
}

// Client handles optional BYOK OpenAI-compatible completions.
type Client struct {
	db         *sql.DB
	httpClient *http.Client
}

// NewClient creates a BYOK LLM client.
func NewClient(db *sql.DB) *Client {
	return &Client{
		db: db,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) resolve() (baseURL, model, apiKey, source string) {
	baseURL = DefaultBaseURL
	model = DefaultModel
	source = "none"

	var dbURL, dbModel, dbKey string
	err := c.db.QueryRow(`SELECT base_url, model, api_key FROM llm_config WHERE id = 1`).Scan(&dbURL, &dbModel, &dbKey)
	if err == nil {
		if strings.TrimSpace(dbURL) != "" {
			baseURL = strings.TrimSpace(dbURL)
		}
		if strings.TrimSpace(dbModel) != "" {
			model = strings.TrimSpace(dbModel)
		}
		if strings.TrimSpace(dbKey) != "" {
			apiKey = strings.TrimSpace(dbKey)
			source = "db"
		}
	}

	if apiKey == "" {
		if envKey := strings.TrimSpace(os.Getenv("ALMANAC_LLM_API_KEY")); envKey != "" {
			apiKey = envKey
			source = "env"
			if envURL := strings.TrimSpace(os.Getenv("ALMANAC_LLM_BASE_URL")); envURL != "" {
				baseURL = envURL
			}
			if envModel := strings.TrimSpace(os.Getenv("ALMANAC_LLM_MODEL")); envModel != "" {
				model = envModel
			}
		}
	}

	return strings.TrimRight(baseURL, "/"), model, apiKey, source
}

// GetPublicConfig returns masked BYOK configuration.
func (c *Client) GetPublicConfig() PublicConfig {
	baseURL, model, apiKey, source := c.resolve()
	return PublicConfig{
		Configured: apiKey != "",
		Source:     source,
		BaseURL:    baseURL,
		Model:      model,
		MaskedKey:  maskKey(apiKey),
	}
}

// SaveConfig stores optional BYOK settings in SQLite. Passing an empty APIKey clears the stored DB key.
func (c *Client) SaveConfig(in ConfigInput) (PublicConfig, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		model = DefaultModel
	}
	apiKey := strings.TrimSpace(in.APIKey)

	// Preserve existing key if user passes special sentinel "__KEEP__".
	if apiKey == "__KEEP__" {
		_, _, existingKey, src := c.resolve()
		if src == "db" {
			apiKey = existingKey
		} else {
			apiKey = ""
		}
	}

	_, err := c.db.Exec(`
		INSERT INTO llm_config (id, base_url, model, api_key, updated_at)
		VALUES (1, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			base_url = excluded.base_url,
			model = excluded.model,
			api_key = excluded.api_key,
			updated_at = excluded.updated_at
	`, baseURL, model, apiKey, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return PublicConfig{}, err
	}
	return c.GetPublicConfig(), nil
}

// Enhance generates a short, grounded, non-predictive entertainment reflection using the user's BYOK key.
func (c *Client) Enhance(ctx context.Context, reqData EnhanceRequest) (string, error) {
	baseURL, model, apiKey, _ := c.resolve()
	if apiKey == "" {
		return "", errors.New("API-ключ LLM не настроен (это необязательная функция)")
	}

	systemPrompt := "Ты спокойный редактор персонального альманаха. Напиши короткий, доброжелательный развлекательный комментарий на русском языке (2–3 предложения, без мистических обещаний и без советов по здоровью/финансам)."
	userPrompt := fmt.Sprintf("Дата: %s. Раздел: %s. Знак: %s. Карта: %s. Базовый текст: %s. Сделай мягкую, ясную заметку-рефлексию для этого дня.",
		reqData.Date, reqData.Kind, reqData.Zodiac, reqData.CardTitle, reqData.BaseText)

	payload := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"max_tokens":  180,
		"temperature": 0.7,
	}
	bodyBytes, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("не удалось связаться с LLM API: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("LLM API вернул HTTP %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", errors.New("некорректный ответ LLM API")
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("LLM API вернул пустой ответ")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

func maskKey(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "…" + key[len(key)-4:]
}
