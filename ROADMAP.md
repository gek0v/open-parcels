# Open Parcels — Flagship Product & Ecosystem Roadmap

> **Ecosystem Flagship #1** alongside [`open-parcels-app`](https://github.com/gek0v/open-parcels-app).  
> Focused on deterministic quality, English-first showcase documentation, single-command distribution, and seamless parity between the Go engine, CLI, MCP server, REST API, and mobile app.

---

## Current Baseline (Post-PR #71 on `main`)

- **Latest Tag:** `v1.0.2` (20 commits behind `main` HEAD `d0504a6`).
- **Delivered on `main` since `v1.0.2`:**
  - Strict canonical error handling (`ErrShipmentNotFound`, `ErrPostalCodeRequired`, `ErrCarrierBlocked`, `ErrCarrierNotImplemented`) with no silent mocks (`#48`).
  - `CarrierAdapter` capability interface & centralized HTTP/TLS transport (`#49`, `#69`).
  - Unit vs live integration test separation (`//go:build integration`) and scheduled canary CI (`#50`, `#62`, `#69`).
  - Real adapters & scrapers: **Cainiao** (`#51`), **Correos Express** (`#52`), **Correos España** (`#53`), **SEUR & GLS Spain** (`#54`), **DHL Express/Paket** (`#55`), **UPS & FedEx B2B OAuth2** (`#56`), **MRW, Nacex, CTT Express, YunExpress** (`#66`/`#69`), and **InPost / InPost.it** live + time-proximity hub enrichment (`#61`, `#70`).
  - Optimized heuristic detector with length/charset pre-filtering & country boost (`#57`).
  - MCP diagnostics (`check_carrier_status`, `is_live_data`, `postal_code`) (`#58`).
  - Async polling, HMAC webhooks with SSRF protection, SQLite persistent storage (`modernc.org/sqlite`), smart status TTL cache, Bearer/API Key auth & rate limiting (`#59`, `#63`, `#64`, `#65`/`#69`).
  - Embedded web developer dashboard (`GET /` via `embed.FS`) and `GET /api/v1/capabilities` (`#68`, `#71`).

---

## Milestone 1 — Release `v1.1.0` & English-First Showcase

**Goal:** Ship a polished, verified `v1.1.0` release of `open-parcels` with multi-platform binaries and an English-first GitHub storefront with visual demos.

### Scope & Tasks
1. **Pre-Release Hygiene & Version Alignment**
   - Unify runtime version reporting (currently hardcoded as `v1.0.2` in `cmd/commands.go` and `1.0.0` in `pkg/server/handlers.go`, `pkg/mcp/server.go`, `pkg/ui/web/index.html`, and `Dockerfile`).
   - Fix minor dashboard quick-chip slug mismatch in `pkg/ui/web/index.html` (`inpost-italy` ➔ `inpost-it`).
   - Update `Dockerfile` to copy `go.sum` alongside `go.mod` and align default build `VERSION`.
   - Verify full test suite (`go test -count=1 ./...`) and cross-platform `CGO_ENABLED=0` build compatibility.
2. **Release Notes & `v1.1.0` Preparation**
   - Update `CHANGELOG.md` with a comprehensive `## [1.1.0]` Keep-a-Changelog section (matching `.github/workflows/release.yml` extraction rules).
   - Prepare tag `v1.1.0` and verify `.github/workflows/release.yml` multi-platform artifact builds (`linux`, `darwin`, `windows` for `amd64`/`arm64` + `checksums.txt`). *(Publish only after explicit user confirmation.)*
3. **English-First `README.md` & Visual Showcase**
   - Migrate `README.md` to clean, scannable English (optionally preserving `README.es.md`).
   - Dark/light-friendly header, badges, and immediate Quick Start (`CLI`, `MCP Server`, `Docker` / `REST API`, Embedded Web UI at `GET /`).
   - Clear Carrier Matrix table distinguishing **Live Public Adapters** vs **B2B Enterprise (OAuth2/API Key)** vs **Heuristic Catalog (+1,500)**.
   - Add visual demos under `docs/assets/`: terminal CLI showcase GIF/SVG and live screenshot of the embedded Web Dashboard (`/`).
   - Document `GET /api/v1/capabilities` and `GET /` in `docs/API.md` (and update `docs/CARRIERS.md` / `docs/MCP.md` to English or sync latest adapters like `inpost-it`).

---

## Milestone 2 — Coordination with `open-parcels-app` (`v1.6.0`)

**Goal:** Guarantee stable, versioned API contracts between the Go backend engine (`v1.1.0`) and the mobile app (`open-parcels-app` `v1.6.0`).

### Scope & Tasks
1. **Contract Stabilization (`GET /api/v1/capabilities`)**
   - Formalize JSON schema in `docs/API.md` and `docs/openapi.json` (`slug`, `name`, `country`, `mode`, `is_live_adapter`, `requires_postal_code`, `requires_auth`, `supports_proof_of_delivery`, `supports_live_api`, `supports_web_scraping`).
   - Add contract/regression tests ensuring backward compatibility for fields consumed by `open-parcels-app`.
2. **Mobile Parity Verification**
   - Validate parity for InPost / InPost.it hub locations (`#70`), SEUR/GLS postal-code error payloads (`ErrPostalCodeRequired`), MRW/Nacex/CTT/YunExpress live outputs, and timezone-normalized merged timelines.

---

## Milestone 3 — One-Command Distribution & Continuous Carrier Expansion

**Goal:** Make installation effortless across ecosystems and grow live carrier coverage continuously with deterministic tests.

### Scope & Tasks
1. **Single-Command Distribution**
   - Ensure `go install github.com/gek0v/open-parcels@latest` works out of the box (clean `go.mod`, embedded `pkg/ui/web` assets).
   - Automated multi-platform GitHub Releases (`release.yml`) with prebuilt archives and SHA256 checksums.
   - Publish multi-arch container images to GitHub Container Registry (`ghcr.io/gek0v/open-parcels`).
   - Optional Homebrew tap (`gek0v/homebrew-tap`) formula for macOS/Linux users.
2. **Continuous Carrier Expansion**
   - Maintain a prioritized backlog of high-demand international carriers (e.g., USPS, Royal Mail, Colissimo/La Poste, PostNL, BRT, Paack, DPD) with recorded golden fixtures (`testdata/fixtures/`), unit tests, and canary checks (`canary.yml`).
