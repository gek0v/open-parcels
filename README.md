<div align="center">

# 📦 Open Parcels (`open-parcels`)

**Self-hosted, single-binary universal parcel tracking engine, CLI, REST daemon & MCP server in Go.**

[![Go Version](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![Release](https://img.shields.io/github/v/release/gek0v/open-parcels?style=flat-square&color=0284c7)](https://github.com/gek0v/open-parcels/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/gek0v/open-parcels/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/gek0v/open-parcels/actions/workflows/ci.yml)
[![ParcelsApp v4](https://img.shields.io/badge/API-ParcelsApp%20v4%20Compatible-f59e0b?style=flat-square)](docs/API.md)
[![MCP Protocol](https://img.shields.io/badge/MCP-JSON--RPC%202.0-8b5cf6?style=flat-square)](docs/MCP.md)
[![License: MIT](https://img.shields.io/badge/License-MIT-10b981?style=flat-square)](LICENSE)

**English** | [Español](README.es.md)

[Quick Start](#-quick-start) • [Visual Demos](#-visual-demos) • [Carrier Matrix](#-carrier-integration-matrix) • [CLI & Server](#-usage) • [MCP for AI](#-mcp-server-ai-agents) • [Roadmap](ROADMAP.md)

</div>

---

**Open Parcels** replaces paid tracking SaaS APIs with a fast, deterministic, zero-dependency Go binary. It combines an ultra-fast **1,500+ carrier heuristic detector** (< 20 µs), **live public/B2B carrier adapters**, **multi-carrier handover merging**, an **embedded web developer dashboard (`GET /`)**, **SQLite persistence**, **ParcelsApp v4 API compatibility**, and a native **Model Context Protocol (MCP)** server.

---

## ✨ Key Capabilities

* **⚡ Sub-20µs Auto-Detection + Mathematical Checksums**: Validates barcodes across 1,500+ couriers using pre-filtered regex rules and checksum algorithms (**UPU S10 Mod 11**, **UPS 1Z Mod 10**, **IATA AWB Mod 7**, **ISO 6346 Ocean Containers**) with destination-country confidence boosting.
* **🌐 Real Live & B2B Carrier Adapters**: Direct integrations for **InPost / InPost.it** (ShipX + Astro SSR hub enrichment), **Cainiao Global**, **Correos España**, **Correos Express**, **SEUR**, **GLS Spain**, **MRW**, **Nacex**, **CTT Express**, **YunExpress**, plus OAuth2/API Key connectors for **DHL Express/Paket**, **UPS**, **FedEx**, and **Colissimo / La Poste**.
* **🔀 Multi-Carrier Handover & Timezone Normalization**: Automatically chains international legs with domestic last-mile couriers (*e.g., Cainiao ➔ Correos Express*, *YunExpress ➔ CTT/Correos*), normalizes event timestamps across timezones, and deduplicates overlapping milestones.
* **🖥️ Embedded Web Developer Dashboard (`GET /`)**: Zero-Node.js interactive inspector and live carrier capabilities matrix compiled straight into the Go binary via `embed.FS`.
* **🔒 Production-Ready Daemon**: Pure-Go **SQLite** persistent cache (`modernc.org/sqlite`) with status-aware TTL, **Bearer / API Key** auth, token-bucket **rate limiting**, and **HMAC-SHA256 webhooks** with exponential retries and SSRF protection.
* **🤖 Native MCP Server (`stdio` & HTTP `/mcp`)**: Ready for Claude Desktop, Cursor, and autonomous agents, including `check_carrier_status` diagnostics and `is_live_data` provenance metadata.
* **🚫 Zero Silent Mocks**: Authentic errors (`ErrShipmentNotFound`, `ErrPostalCodeRequired`, `ErrCarrierBlocked`, `ErrCarrierNotImplemented`) unless `--mock` / `allow_simulated=true` is explicitly requested.

---

## 🎬 Visual Demos

### 1. Interactive Terminal CLI (`open-parcels track`)

![Open Parcels CLI Demo](docs/assets/cli-demo.gif)

### 2. Embedded Web Developer Dashboard (`GET /`)

<details open>
<summary><b>Tracking Inspector & Multi-Stage Journey Timeline</b></summary>

![Web Dashboard Tracking Inspector](docs/assets/dashboard-inspector.png)

</details>

<details>
<summary><b>Live Carrier Capabilities & Health Matrix (<code>GET /api/v1/capabilities</code>)</b></summary>

![Web Dashboard Carrier Matrix](docs/assets/dashboard-matrix.png)

</details>

---

## ⚡ Quick Start

### Option 1: Install via Go (`go install`)

```bash
go install github.com/gek0v/open-parcels@latest
open-parcels version
```

### Option 2: Prebuilt Binaries (Linux, macOS, Windows)

Download the latest archive from **[GitHub Releases](https://github.com/gek0v/open-parcels/releases)**, extract `open-parcels`, and run:

```bash
# Track a live package in terminal
open-parcels track 75616714 --carrier inpost-it

# Start the REST API + Embedded Web Dashboard + MCP server
open-parcels serve --port 8080
# Open http://localhost:8080 in your browser
```

### Option 3: Docker (GHCR or Local Build)

```bash
# Run prebuilt multi-arch image from GitHub Container Registry:
docker run --rm -p 8080:8080 ghcr.io/gek0v/open-parcels:latest

# Or via docker compose / local build:
docker compose up -d
```

### Option 4: Build from Source (`Go 1.23+`)

```bash
git clone https://github.com/gek0v/open-parcels.git
cd open-parcels
go build -o open-parcels .
```

---

## 🚦 Carrier Integration Matrix

Open Parcels separates **real live adapters** from **heuristic catalog entries** for full production transparency (see [docs/CARRIERS.md](docs/CARRIERS.md)):

| Tier | Integration Mode | Couriers | Requirements |
| :--- | :--- | :--- | :--- |
| 🟢 **Live Public** | REST API / SSR Scraper | **InPost** (`inpost`, `inpost-es`, `inpost-it`), **Cainiao** (`cainiao`), **Correos España** (`correos-spain`), **Correos Express** (`correosexpress`), **SEUR** (`seur`), **GLS Spain** (`asm-gls-spain`), **MRW** (`mrw-spain`), **Nacex** (`nacex-spain`), **CTT Express** (`ctt-express`), **YunExpress** (`yunexpress`) | Zero private keys (`-z <postal_code>` for InPost ES, SEUR, GLS) |
| 🟡 **B2B / Auth API** | Official OAuth2 / API Key | **DHL Express** (`dhl-express`), **DHL Paket** (`dhl-parcel`), **UPS** (`ups`), **FedEx** (`fedex`), **Colissimo / La Poste** (`colissimo`, `la-poste`) | `DHL_API_KEY`, `UPS_CLIENT_ID`/`SECRET`, `FEDEX_CLIENT_ID`/`SECRET`, `LAPOSTE_API_KEY` |
| ⚪ **Catalog (+1,500)** | Detection & Checksum Rules | 1,500+ global couriers across 17 regional catalogs (USPS, Royal Mail, PostNL, Ocean ISO 6346, Air Cargo IATA) | Heuristic detection & tracking URL generation ([Contribute an adapter →](docs/CARRIER_GUIDE.md)) |

---

## 💻 Usage

### CLI Commands

```bash
# Auto-detect carrier and render visual progress + timeline
open-parcels track LP00561234567890 --country ES --lang en

# Track with postal code (required by SEUR, GLS Spain, InPost ES)
open-parcels track PQ4F6P07000000000000000 --carrier correos-spain -z 28001

# Machine-readable JSON output
open-parcels track 1Z9999999999999999 --mock --json

# Auto-detect candidate carriers & confidence scores
open-parcels detect 1Z9999999999999999

# Search the 1,500+ carrier catalog
open-parcels carriers --query express
```

### REST API & Embedded Web Dashboard (`open-parcels serve`)

Start the daemon with optional SQLite persistence, API Key auth, and rate limiting:

```bash
open-parcels serve \
  --port 8080 \
  --db ./open-parcels.db \
  --api-key my-secret-token \
  --rate-limit 20/s
```

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Embedded HTML5 Developer Dashboard & Carrier Matrix |
| `GET` | `/health` | Service health check and runtime version |
| `GET` | `/api/v1/carriers` | Searchable carrier catalog (`?query=`) |
| `GET` | `/api/v1/capabilities` | Live capability & operational mode matrix per adapter |
| `GET` | `/api/v1/detect?number=...` | Carrier candidate auto-detection (`&country=`) |
| `GET` / `POST` | `/api/v1/track` | Track shipment (`?number=&carrier=&postal_code=&country=&lang=`) |
| `POST` | `/trackings` | **ParcelsApp v4 API** compatible batch tracking (`webhook_url`, `webhook_secret`) |
| `GET` | `/trackings/:request_id` | **ParcelsApp v4 API** async job status & result |
| `POST` | `/mcp` | Streamable HTTP endpoint for MCP agents |

Full payloads, HMAC webhook verification, and cURL examples: **[docs/API.md](docs/API.md)**.

---

## 🤖 MCP Server (AI Agents)

Expose parcel tracking natively to **Claude Desktop**, **Cursor**, or custom LLM agents via `stdio` or HTTP `/mcp`.

### Claude Desktop / Cursor (`claude_desktop_config.json`)

```json
{
  "mcpServers": {
    "open-parcels": {
      "command": "open-parcels",
      "args": ["mcp"]
    }
  }
}
```

**Exposed MCP Tools:**
- `track_shipment` — Multi-carrier tracking with `is_live_data` provenance and postal code support.
- `detect_carrier` — Confidence-ranked carrier detection (`?country=` boost).
- `list_carriers` — Catalog search across 1,500+ operators.
- `check_carrier_status` — Inspect operational mode (`live_api`, `public_scraper`, `catalog`) & capability flags.
- `estimate_delivery` — Normalized delivery progress & transit-day calculation.

See **[docs/MCP.md](docs/MCP.md)** for HTTP transport, Bearer auth, and full JSON-RPC schemas.

---

## 🏛️ Project Structure

```text
open-parcels/
├── cmd/                # CLI commands (track, detect, carriers, serve, mcp, version)
├── docs/               # Technical docs (API.md, ARCHITECTURE.md, CARRIERS.md, MCP.md)
├── pkg/
│   ├── carriers/       # Live/B2B carrier drivers, HTTP/TLS transport & 17 regional catalogs
│   ├── detector/       # Sub-20µs regex & checksum engine (UPU S10, Mod 10, Mod 7, ISO 6346)
│   ├── engine/         # Multi-carrier orchestrator, timezone-aware merger & smart cache
│   ├── mcp/            # Model Context Protocol JSON-RPC 2.0 server (stdio + HTTP)
│   ├── models/         # Canonical domain contracts, errors & runtime versioning
│   ├── server/         # REST API daemon, ParcelsApp v4 compat, webhooks & rate limiter
│   ├── storage/        # Pure-Go SQLite persistent store & in-memory fallback
│   └── ui/
│       ├── render.go   # Terminal ANSI card, progress bar & timeline renderer
│       └── web/        # Embedded HTML5 developer dashboard (//go:embed)
├── testdata/fixtures/  # Deterministic golden JSON/HTML fixtures for offline tests
├── Dockerfile          # Multi-stage static Alpine build
└── ROADMAP.md          # Ecosystem flagship roadmap (v1.1.0 & beyond)
```

---

## 🧪 Testing

```bash
# Run deterministic offline unit & integration test suite
go test -count=1 ./...

# Run live network canary checks against real carrier portals (optional)
go test -v -tags=integration ./pkg/carriers/...
```

---

## 📚 Documentation & Community

* 🏛️ **[Architecture Guide](docs/ARCHITECTURE.md)**
* 🌐 **[REST API Reference](docs/API.md)**
* 🤖 **[MCP Integration Guide](docs/MCP.md)**
* 📦 **[Carrier Status Matrix](docs/CARRIERS.md)**
* 🛠️ **[Carrier Adapter Developer Guide](docs/CARRIER_GUIDE.md)**
* 🗺️ **[Project Roadmap](ROADMAP.md)**
* 🤝 **[Contributing Guide](CONTRIBUTING.md)** • 🔒 **[Security Policy](SECURITY.md)**

---

## 📄 License

[MIT License](LICENSE). Built as a fast, transparent, self-hostable alternative to proprietary parcel tracking APIs.
