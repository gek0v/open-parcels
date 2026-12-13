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

## Milestone 1 — Release `v1.1.0` & English-First Showcase ✅ COMPLETED

**Goal:** Ship a polished, verified `v1.1.0` release of `open-parcels` with multi-platform binaries and an English-first GitHub storefront with visual demos.

### Scope & Tasks
1. **Pre-Release Hygiene & Version Alignment** ✅
2. **Release Notes & `v1.1.0` Publication** ✅ (`#72`, [`v1.1.0`](https://github.com/gek0v/open-parcels/releases/tag/v1.1.0))
3. **English-First `README.md` & Visual Showcase** ✅ (`README.md`, `README.es.md`, `docs/assets/`)

---

## Milestone 2 — Coordination with `open-parcels-app` (`v1.6.0`) ✅ COMPLETED

**Goal:** Guarantee stable, versioned API contracts between the Go backend engine (`v1.2.0`) and the mobile app (`open-parcels-app` `v1.6.0`).

### Scope & Tasks
1. **Contract Stabilization (`GET /api/v1/capabilities`)** ✅
   - Formalized JSON schema in `docs/API.md` and `docs/openapi.json` (`slug`, `name`, `country`, `mode`, `is_live_adapter`, `requires_postal_code`, `requires_auth`, `supports_proof_of_delivery`, `supports_live_api`, `supports_web_scraping`, and canonical errors).
   - Added contract/regression tests (`TestCapabilitiesContractStability`, `TestTrackV1CanonicalErrorContract`) ensuring backward compatibility for fields consumed by `open-parcels-app`.
2. **Mobile Parity Verification** ✅
   - Validated parity for InPost / InPost.it hub locations (`#70`), SEUR/GLS postal-code error payloads (`ErrPostalCodeRequired`), MRW/Nacex/CTT/YunExpress live outputs, and timezone-normalized merged timelines across DST boundaries.

---

## Milestone 3 — One-Command Distribution & Continuous Carrier Expansion (In Progress — `v1.2.0`)

**Goal:** Make installation effortless across ecosystems and grow live carrier coverage continuously with deterministic tests.

### Scope & Tasks
1. **Single-Command Distribution**
   - [x] `go install github.com/gek0v/open-parcels@latest` compatibility & `CGO_ENABLED=0` multi-platform compilation.
   - [x] Automated multi-platform GitHub Releases (`release.yml`) with prebuilt archives and SHA256 checksums.
   - [x] Automated multi-arch container image publishing to GitHub Container Registry (`ghcr.io/gek0v/open-parcels`) in `release.yml`.
   - [ ] Optional Homebrew tap (`gek0v/homebrew-tap`) formula for macOS/Linux users.
2. **Continuous Carrier Expansion**
   - [x] **Colissimo / La Poste** (`colissimo`, `la-poste` via Suivi v2 REST API + fixtures & unit tests in `v1.2.0`).
   - [ ] Prioritize remaining international carriers (USPS, Royal Mail live adapter, PostNL, BRT, Paack, DPD) with recorded golden fixtures (`testdata/fixtures/`), unit tests, and canary checks (`canary.yml`).
