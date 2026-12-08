# AGENTS.md — Almanac Architecture & Engineering Contract

## 1. Project Overview
**Almanac** is a single-binary personal calendar, habit tracker, entertainment widget (horoscope, daily intention, Tarot, dice), and explainable adaptive RSS news portal.

- **Backend**: Go 1.27 (`net/http`, `modernc.org/sqlite` pure-Go SQLite, `github.com/mmcdole/gofeed`, `golang.org/x/sync`).
- **Frontend**: Vue 3 (`<script setup lang="ts">`) + Vite + TypeScript + Pinia + Tailwind CSS v4 + Lucide icons.
- **Distribution**: `make build` compiles the Vue SPA into `backend/internal/webui/dist/` and embeds it via `//go:embed all:dist` into a single executable `./bin/almanac`.

## 2. Package Boundaries (`backend/internal/`)
- `storage`: SQLite connection, PRAGMAs (`WAL`, `foreign_keys`, `busy_timeout`), embedded SQL migrations (`migrations/*.sql`).
- `profile`: Birth date validation (`YYYY-MM-DD`, no future dates, year >= 1900, age <= 130), exact calendar age (leap-year safe), Western zodiac calculation, age cohort mapping, canonical 8 interest topics.
- `habits`: CRUD for habits, exact `YYYY-MM-DD` check-in isolation, streak calculation, 7-day/30-day history, monthly completion overview.
- `entertainment`: Curated Russian daily intentions, deterministic `(date, zodiac)` horoscopes, 22 Major Arcana Tarot deck, d6/d20 dice rolls, persisted draws/rolls with strict repeat rules.
- `news`: Curated RU & EN RSS/Atom catalog, concurrent fetching with timeouts and SSRF protection for custom URLs, HTML stripping, stop-word-filtered keyword extraction, honest health status (`ok` / `stale_cache` / `unavailable`).
- `ranking`: Pure scoring functions (`engine.go`) + persisted weights/feedback/events/snapshots (`service.go`), explainability factors, rank deltas (`prevRank - newRank`), and one-click reset.
- `llm`: Optional BYOK OpenAI-compatible `/chat/completions` client; disabled by default, never required, masks API keys in responses.
- `httpapi`: REST JSON endpoints on `http.ServeMux`, structured error payloads `{ "error": ..., "fields": ... }`, dev CORS for `localhost:5173`.
- `webui`: `//go:embed all:dist` static SPA handler with clean fallback.

## 3. Data Honesty & Adaptation Invariants
1. **No fake news**: Never invent or substitute fictional articles when an RSS feed fails. Always surface exact per-source status (`unavailable` or `stale_cache`) and `last_error`.
2. **Entertainment clarity**: Horoscope, daily intention, Tarot, and dice MUST carry explicit entertainment disclaimers (`Развлечение · не является прогнозом`).
3. **Action-gated entertainment**: Tarot card draws and dice rolls MUST only appear after explicit user interaction and obey documented repeat rules.
4. **Date-scoped state**: Changing `selectedDate` (`YYYY-MM-DD`) in the calendar drives habits, daily intention, horoscope, Tarot draws, and dice logs for that date.
5. **Explainable & reversible adaptation**:
   - All scoring weights are clamped (`topic` `[-2.50, +2.50]`, `source` `[-2.00, +2.00]`, `keyword` `[-1.00, +1.00]` per keyword / `[-1.50, +1.50]` total).
   - Non-zero scoring factors MUST sum accurately to the reported article score.
   - Toggling feedback off reverses its exact delta; `ResetAdaptation` clears learned weights & feedback back to initial defaults while preserving profile & habits.

## 4. Visual & Motion Design Contract (Apple Minimalism)
- **Palette**: Monochrome neutral surfaces (`#F5F5F7`/`#FFFFFF` light, `#000000`/`#161618` dark) + Apple Signal Blue (`#0071E3` light, `#2997FF` dark).
- **Strictly Forbidden**: Pink, purple, violet, neon colors, colored glow shadows, cluttered badge/pill salads, meaningless filler text.
- **Geometry**: Airy spacing, large tactile elements, rounded corners (`rounded-[28px]`–`rounded-[32px]` bento tiles, `rounded-[20px]` inner cards, `rounded-full` primary controls).
- **Cinematic Motion**: Smooth easing (`cubic-bezier(0.22, 1, 0.36, 1)` and `cubic-bezier(0.16, 1, 0.3, 1)`), `<TransitionGroup>` FLIP reordering on news feed updates, smooth 3D perspective card flip for Tarot and 3D tumble for dice, respecting `@media (prefers-reduced-motion: reduce)`.

## 5. Verification Commands
- `make test` — Run Go race-detector unit/integration tests and Vitest frontend tests.
- `make lint` — Run `go vet ./...` and `vue-tsc --noEmit`.
- `make build` — Build frontend bundle and compile single Go binary `./bin/almanac`.
- `make dev` — Run Go backend (`:8080`) and Vite dev server (`:5173`) concurrently.
