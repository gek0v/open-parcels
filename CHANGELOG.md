# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.2.0] - 2026-12-13

### Added
- **Colissimo / La Poste Official Suivi v2 Adapter (`colissimo`, `la-poste`, `laposte`)**: Replaced legacy stub with a real REST API integration (`api.laposte.fr/suivi/v2/idships/{code}`, `X-Okapi-Key` via `LAPOSTE_API_KEY` / `COLISSIMO_API_KEY`), full French/Spanish/English event & status normalization, `ErrCarrierNotImplemented` / `ErrCarrierBlocked` / `ErrShipmentNotFound` error handling, recorded golden fixtures in `testdata/fixtures/`, and unit tests (`pkg/carriers/colissimo_test.go`).
- **Multi-Arch GHCR Container Publishing (`release.yml`)**: Automated `linux/amd64` + `linux/arm64` Docker build & push to `ghcr.io/gek0v/open-parcels` using `GITHUB_TOKEN` (`packages: write`) alongside multi-platform release binaries and SHA256 checksums.
- **OpenAPI v3 & API Contract Formalization (`docs/openapi.json`, `docs/API.md`)**: Documented native Open Parcels v1 paths (`/health`, `/api/v1/capabilities`, `/api/v1/carriers`, `/api/v1/detect`, `/api/v1/track`) with canonical error codes (`POSTAL_CODE_REQUIRED`, `SHIPMENT_NOT_FOUND`, `CARRIER_NOT_IMPLEMENTED`, `CARRIER_RATE_LIMITED`, `CARRIER_BLOCKED`, `SCRAPER_ERROR` / `SCRAPER_SCHEMA_CHANGED`, `CARRIER_UNAVAILABLE`) for `open-parcels-app v1.6.0+` parity.
- **Mobile Parity & Regression Test Suite**: Added HTTP contract tests (`TestCapabilitiesContractStability`, `TestTrackV1CanonicalErrorContract`), adapter parity checks (`TestMobileParity_*` covering InPost.it hub locations, SEUR/GLS postal-code enforcement, and MRW/Nacex/CTT/YunExpress fixtures), and DST-boundary timezone merge tests (`TestMergeShipmentsYunExpressColissimoSummerDST`).

### Changed
- Bumped default runtime version across `pkg/models/version.go`, `cmd/commands.go`, `Dockerfile`, and `release.yml` fallback to `v1.2.0`.
- Registered `colissimo` / `la-poste` live adapter precedence before regional catalog registration in `pkg/carriers/carrier.go`.
- Updated `README.md`, `README.es.md`, `docs/CARRIERS.md`, and `ROADMAP.md` (marking Milestone 1 and Milestone 2 completed).

## [1.1.0] - 2026-12-12

### Added
- **Embedded Web Developer Dashboard (`GET /`)**: Single-binary HTML5 diagnostic UI served via `//go:embed` with interactive Tracking Inspector, visual multi-stage journey progress, milestone timeline, raw JSON viewer, API key modal, and live **Carrier Capabilities & Health Matrix** (`GET /api/v1/capabilities`) (#68, #71).
- **Live Public Carrier Adapters**: Real network tracking integrations with deterministic fixtures for **Correos Express** (#38, #52), **Correos España** (UPU S10 + pickup office metadata) (#39, #53), **SEUR & GLS Spain** (with postal code validation) (#40, #54), **MRW Spain**, **Nacex Spain**, **CTT Express**, and **YunExpress** (#66, #69).
- **B2B Enterprise OAuth2 & API Key Adapters**: Official corporate connectors for **DHL Express / DHL Paket** (#42, #55) and **UPS / FedEx** with in-memory OAuth2 token caching (#43, #56).
- **Persistent SQLite Storage & Smart Status TTL Cache**: Embedded CGo-free SQLite storage (`modernc.org/sqlite`) with automatic schema migration, async job persistence, and status-aware TTL caching (#63, #69).
- **Webhook Reliability & Security**: Exponential retry dispatcher with `Parcels-Signature` HMAC-SHA256 signing and SSRF private-IP protection (#64, #69).
- **Authentication & Rate Limiting Middleware**: Optional `Bearer` / `X-API-Key` constant-time auth and per-client token-bucket rate limiting across REST and `/mcp` endpoints (#65, #69).
- **MCP Diagnostics & Metadata**: Added `check_carrier_status` MCP tool, `is_live_data` metadata, and `postal_code` parameter support (#45, #58).
- **Canary CI & Scraper Break Detection**: Automated WAF/schema break detection (`ErrCarrierBlocked`) and scheduled canary workflow (`canary.yml`) separating offline unit tests from `//go:build integration` live checks (#37, #50, #62).
- **Unified Runtime Versioning & English Flagship Showcase**: Shared `models.Version` propagated from `cmd.Version` across CLI, `/health`, MCP `initialize`, and the embedded web dashboard; English-first `README.md` with visual CLI/Web demos (`README.es.md` retained) and `ROADMAP.md`.

### Changed
- **Zero Silent Mocks Policy**: Removed fallback simulated tracking fabrication on live carriers; engine now surfaces canonical typed errors (`ErrShipmentNotFound`, `ErrPostalCodeRequired`, `ErrCarrierBlocked`, `ErrCarrierNotImplemented`) unless simulated mode is explicitly enabled (#35, #48).
- **Detector Optimization**: Pre-compiled regex rules with length/charset pre-filtering and destination country confidence boost (#44, #57).
- **Timezone Normalization in Multi-Carrier Merger**: Normalized timestamps across regional timezones when merging international origin and local last-mile timelines (#67, #69).
- **Standardized `CarrierAdapter` & HTTP Transport**: Unified `CarrierCapabilities` metadata and shared TLS/timeout/proxy HTTP transport (`OPEN_PARCELS_PROXY`) (#36, #49).

### Fixed
- **InPost / InPost.it Live Tracking & Hub Locations**: Fixed live ShipX + Astro SSR parsing, status normalization, HTTP/2 compatibility, dynamic origin country detection, and time-proximity hub location enrichment with smart auto-detect fallback (#61, #70).
- **Cainiao Live Adapter**: Removed legacy hardcoded bypasses and added anti-bot/WAF detection with golden fixtures (#41, #51).
- **ParcelsApp v4 Async Polling**: Added asynchronous tracking job lifecycle, TTL eviction, and webhook triggers (#46, #59).
- **Dockerfile Build Hygiene**: Included `go.sum` during Docker dependency caching and aligned default `VERSION` build arg.

## [1.0.2] - 2026-11-07

### Added
- **Live InPost / Mondial Relay Integration**: Consulta HTTP real contra inpost.es mediante SSR Astro Island, extrayendo hitos auténticos, fechas verídicas y código de evento (ej. CRE.1001).
- **Soporte de Código Postal de Destino**: Flags CLI `--postal-code` (`-z`), soporte en endpoints REST y herramientas MCP. Validación estricta para carriers que requieren código postal.

### Fixed
- **Eliminación de Mocks Silenciosos**: Fin de los datos inventados con `time.Now()`. Si una guía no existe o el CP es erróneo, el sistema devuelve error legítimo `NOT_FOUND` o `MISSING_POSTAL_CODE`.
- **Corrección Semántica en Normalizador**: Distinción estricta de 'being delivered' / 'to be delivered' como `OUT FOR DELIVERY` (85%) evitando falsos positivos de estado `DELIVERED` (100%).

## [1.0.0] - 2026-11-05

### Added

#### Core Engine & Architecture
- **Universal Parcel Tracking Engine**: Modular, high-performance tracking orchestrator written in Go.
- **Intelligent Carrier Auto-Detection**:
  - Regular expression and prefix heuristics with confidence scoring (0.0 to 1.0).
  - Mathematical checksum algorithms:
    - **UPU S10 Modulo 11** (international postal items).
    - **UPS 1Z Modulo 10** alphanumeric checksum.
    - **IATA AWB Modulo 7** air cargo waybills.
    - **ISO 6346** ocean container BIC identification and check digit calculation.
  - Destination country hint reinforcement (`--country`) for disambiguation.
- **Multi-Carrier Journey & Event Merging**:
  - End-to-end tracking of international origin legs, customs handovers, and domestic last-mile delivery legs (e.g., Cainiao ➔ Correos Express, YunExpress ➔ Correos España, SpeedPAK ➔ Local Courier).
  - Chronological descending event fusion with 2-hour sliding window deduplication.
- **Universal State Normalization**:
  - 8 canonical normalized package statuses: `pending`, `info_received`, `in_transit`, `out_for_delivery`, `delivered`, `failed_attempt`, `exception`, `expired`.
  - Dynamic shipment progress percentage calculation (0% to 100%).
  - Localized status descriptions and milestones in English (`en`) and Spanish (`es`).

#### Carrier Catalogs (+1,500 Operators across 17 Regional Groups)
- **China & Hong Kong** (Issue #1, #21): 271 express, e-commerce, and courier networks.
- **Global & Cross-Border Logistics** (Issue #2, #22): 595 global freight forwarders and cross-border consolidators.
- **Asia-Pacific & Oceania / APAC** (Issue #3, #23): 125 domestic and regional postal services and logistics providers.
- **Central & Eastern Europe / CEE & Balkans** (Issue #4, #24): 81 carriers covering Poland, Czechia, Romania, Hungary, and Balkan states.
- **North America** (Issue #5, #25): 42 postal and private couriers across the United States and Canada (USPS, FedEx, UPS, OnTrac, Purolator, Canada Post).
- **Nordic & Baltic Regions** (Issue #6, #26): 23 carriers covering Sweden, Norway, Denmark, Finland, Estonia, Latvia, and Lithuania (PostNord, Bring, Omniva, Itella).
- **Spain** (Issue #7, #19): 24 domestic parcel and express operators (Correos, Correos Express, SEUR, MRW, GLS Spain, CTT Express, Tipsa, Zeleris, Paack).
- **Air Cargo & Airlines** (Issue #8, #27): 136 international commercial airlines and dedicated cargo operators with IATA AWB prefix mapping.
- **Italy & San Marino** (Issue #9, #20): 19 national carriers (Poste Italiane, SDA, BRT Bartolini, Nexive, GLS Italy).
- **France & Monaco** (Issue #10, #28): 22 operators (La Poste, Colissimo, Chronopost, Mondial Relay, Relais Colis).
- **United Kingdom & Ireland** (Issue #11, #29): 38 carriers (Royal Mail, Parcelforce, Evri / Hermes UK, DPD UK, Yodel, An Post).
- **Middle East, Central Asia & Africa / MENA** (Issue #12, #30): 57 operators across GCC, Levant, North Africa, Sub-Saharan Africa, and Central Asia.
- **Germany & DACH Region** (Issue #13, #31): 26 carriers covering Germany, Austria, and Switzerland (DHL Paket, Deutsche Post, Hermes Germany, DPD Germany, Österreichische Post, Swiss Post).
- **Latin America / LATAM** (Issue #14, #32): 25 domestic and regional carriers across Mexico, Brazil, Colombia, Argentina, and Chile (Correios Brasil, Estafeta, Mercado Envíos, Chilexpress, Andreani).
- **Ocean Freight & Shipping Lines** (Issue #15, #33): 49 global maritime container shipping lines (Maersk, MSC, CMA CGM, COSCO, Hapag-Lloyd, ONE, Evergreen).
- **Benelux** (Issue #16, #34): 18 carriers covering Belgium, Netherlands, and Luxembourg (PostNL, bpost, DHL Parcel NL, DPD Belux).
- **Portugal** (Issue #17, #18): Comprehensive Portuguese postal and courier support (CTT Correios de Portugal, CTT Express PT).

#### Interfaces & Consumption Modes
- **Interactive Terminal CLI**:
  - Visual tracking view with ANSI styling, progress meters, and milestone timelines.
  - Commands: `track`, `detect`, `carriers`, `serve`, `mcp`, `version`, `help`.
  - Plain `--json` output flag for scriptable pipeline integration.
- **REST API Server**:
  - High-throughput HTTP API daemon (`open-parcels serve`).
  - Native endpoints: `POST /api/v1/track`, `GET /api/v1/carriers`, `GET /api/v1/detect`.
  - **ParcelsApp v4 API Compatibility**: `POST /trackings` and polling `GET /trackings/:request_id`.
- **Model Context Protocol (MCP) Server**:
  - stdio JSON-RPC 2.0 interface for AI assistants (Claude Desktop, Cursor, Pi).
  - Streamable HTTP `/mcp` endpoint for remote agent integration.
  - Structured tools: `track_package`, `detect_carrier`, `list_carriers`.

#### Documentation & Quality Assurance
- Complete test suite passing across all packages (`pkg/carriers`, `pkg/detector`, `pkg/engine`, `pkg/mcp`, `pkg/server`).
- Comprehensive documentation suite:
  - System Architecture (`docs/ARCHITECTURE.md`)
  - REST API Reference (`docs/API.md`)
  - MCP Integration Guide (`docs/MCP.md`)
  - Carrier Catalog Reference (`docs/CARRIERS.md`)
  - Contribution Standards (`CONTRIBUTING.md`)
  - Security Disclosure Policy (`SECURITY.md`)
