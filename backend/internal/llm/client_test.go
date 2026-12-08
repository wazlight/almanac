package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"almanac/internal/storage"
)

func TestBYOKClientUnconfiguredAndMock(t *testing.T) {
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	t.Setenv("ALMANAC_LLM_API_KEY", "")
	client := NewClient(db)

	if cfg := client.GetPublicConfig(); cfg.Configured {
		t.Fatalf("expected unconfigured LLM by default")
	}
	if _, err := client.Enhance(context.Background(), EnhanceRequest{Kind: "horoscope"}); err == nil {
		t.Fatalf("expected error when calling Enhance without key")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "Спокойный фокус на одном деле сегодня даст лучший результат."}},
			},
		})
	}))
	defer srv.Close()

	cfg, err := client.SaveConfig(ConfigInput{
		BaseURL: srv.URL,
		Model:   "test-model",
		APIKey:  "sk-test-12345678",
	})
	if err != nil {
		t.Fatalf("save config: %v", err)
	}
	if !cfg.Configured || cfg.MaskedKey == "sk-test-12345678" {
		t.Fatalf("expected configured and masked key, got %+v", cfg)
	}

	text, err := client.Enhance(context.Background(), EnhanceRequest{
		Kind:     "horoscope",
		Date:     "2026-12-08",
		Zodiac:   "Стрелец",
		BaseText: "База",
	})
	if err != nil || text == "" {
		t.Fatalf("expected mock enhance response, got %q err=%v", text, err)
	}
}
