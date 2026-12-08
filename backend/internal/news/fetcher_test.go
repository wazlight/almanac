package news

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"almanac/internal/storage"
)

const sampleRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Test Feed</title>
    <item>
      <title>Go 1.27 Performance Improvements &amp; Benchmarks</title>
      <link>https://example.com/go-1-27</link>
      <description>&lt;p&gt;Compiler optimizations and garbage collector benchmarks.&lt;/p&gt;</description>
      <pubDate>Tue, 08 Dec 2026 10:00:00 GMT</pubDate>
    </item>
  </channel>
</rss>`

func TestFetcherSuccessAndHonestFailure(t *testing.T) {
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleRSS))
	}))
	defer okSrv.Close()

	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer failSrv.Close()

	f := NewFetcher(db)
	f.allowPrivateHosts = true

	okSrc, err := f.AddCustomSource(context.Background(), "Working Feed", okSrv.URL, "en", "tech")
	if err != nil {
		t.Fatalf("add ok source: %v", err)
	}
	if okSrc.Status != StatusOK || okSrc.ArticleCount != 1 {
		t.Fatalf("expected status ok and 1 article, got %s (%d)", okSrc.Status, okSrc.ArticleCount)
	}

	failSrc, err := f.AddCustomSource(context.Background(), "Broken Feed", failSrv.URL, "ru", "science")
	if err != nil {
		t.Fatalf("add failing source: %v", err)
	}
	if failSrc.Status != StatusUnavailable || failSrc.LastError == "" || failSrc.ArticleCount != 0 {
		t.Fatalf("expected honest unavailable status with error and 0 fake items, got %+v", failSrc)
	}

	articles, err := f.ListArticles()
	if err != nil {
		t.Fatalf("list articles: %v", err)
	}
	if len(articles) != 1 || articles[0].SourceID != okSrc.ID {
		t.Fatalf("expected strictly 1 real article, got %+v", articles)
	}
}
