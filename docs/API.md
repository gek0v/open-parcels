# Open Parcels REST API Documentation

The `open-parcels` daemon exposes a lightweight, high-performance HTTP REST API supporting both native endpoints (`/api/v1/*`) and drop-in compatibility with **ParcelsApp API v4** (`/trackings`).

Base URL: `http://localhost:8080` (or configured port via `--port`).

---

## 1. Endpoints Overview

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Embedded developer web dashboard (`embed.FS` HTML5 UI). |
| `GET` | `/health` | Health check, service status, and runtime version. |
| `GET` | `/api/v1/carriers` | List all supported carriers (with optional `?query=`). |
| `GET` | `/tracking-carriers` | Alias for `/api/v1/carriers` (ParcelsApp compatibility). |
| `GET` | `/api/v1/capabilities` | Carrier health & capability matrix (`mode`, `is_live_adapter`, `requires_postal_code`, `requires_auth`). |
| `GET` | `/api/v1/detect?number=...` | Detect candidate carriers for a given tracking number. |
| `GET` | `/api/v1/track?number=...` | Direct tracking query via GET parameters. |
| `POST` | `/api/v1/track` | Track a shipment with JSON body. |
| `POST` | `/trackings` | **ParcelsApp v4 API** batch/single tracking request. |
| `GET` | `/trackings/{request_id}` | **ParcelsApp v4 API** lookup by request ID. |
| `POST` | `/mcp` | Streamable HTTP endpoint for Model Context Protocol. |

---

## 2. Native API Endpoints

### 2.1 Health Check (`GET /health`)
Verifies service availability.

**Response (200 OK):**
```json
{
  "service": "open-parcels",
  "status": "ok",
  "time": "2026-11-15T18:00:00Z",
  "version": "1.1.0"
}
```

---

### 2.2 List Carriers (`GET /api/v1/carriers`)

**Query Parameters:**
- `query` (optional): Filter carriers by name, slug, or country code.

**Example Request:**
```bash
curl http://localhost:8080/api/v1/carriers?query=cainiao
```

**Response (200 OK):**
```json
{
  "total": 1,
  "carriers": [
    {
      "slug": "cainiao",
      "name": "Cainiao Global",
      "country": "CN",
      "country_name": "China",
      "type": "cross_border",
      "website": "https://global.cainiao.com",
      "tracking_url": "https://global.cainiao.com/detail.htm?mailNoList=%s"
    }
  ]
}
```

---

### 2.2b Carrier Capabilities Matrix (`GET /api/v1/capabilities`)

Inspects all registered carrier adapters and returns their operational mode (`live_api`, `public_scraper`, or `catalog`) along with integration requirements. **Stable contract** consumed by the embedded web dashboard and mobile clients (`open-parcels-app v1.6.0+`).

**Query Parameters:**
- `query` (optional): Filter carriers by name, slug, or country code.

**Response Schema (`200 OK`):**
- `total` (`integer`): Total number of matching carriers.
- `carriers` (`array<CarrierCapabilityItem>`):
  - `slug` (`string`, required): Canonical carrier identifier (e.g. `inpost-it`, `seur`, `colissimo`).
  - `name` (`string`, required): Display name.
  - `country` (`string`): ISO-2 country code or `GLOBAL`.
  - `country_name` (`string`): Human-readable country name.
  - `type` (`string`): `postal` | `express` | `logistics` | `freight` | `cross_border`.
  - `website` (`string`): Official carrier URL.
  - `tracking_url` (`string`): URL template (`{number}` placeholder).
  - `mode` (`string`, required): `live_api` | `public_scraper` | `catalog`.
  - `status` (`string`, required): Mirrors `mode` (`live_api` | `public_scraper` | `catalog`).
  - `is_live_adapter` (`boolean`, required): `true` if connected to a live REST/scraper driver.
  - `requires_postal_code` (`boolean`, required): `true` if `postal_code` is mandatory (e.g. `seur`, `asm-gls-spain`, `inpost`, `inpost-es`).
  - `requires_auth` (`boolean`, required): `true` if server-side API credentials are required (e.g. `dhl-express`, `ups`, `fedex`, `colissimo`).
  - `supports_proof_of_delivery` (`boolean`, required): `true` if POD metadata may be returned.
  - `supports_live_api` (`boolean`, required): `true` if backed by an official or JSON REST API.
  - `supports_web_scraping` (`boolean`, required): `true` if backed by HTML/SSR extraction.

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/capabilities?query=inpost"
```

**Response (200 OK):**
```json
{
  "total": 3,
  "carriers": [
    {
      "slug": "inpost-it",
      "name": "InPost.it",
      "country": "IT",
      "country_name": "Italy",
      "type": "logistics",
      "website": "https://inpost.it",
      "tracking_url": "https://inpost.it/trova-il-tuo-pacco?number={number}",
      "mode": "live_api",
      "status": "live_api",
      "is_live_adapter": true,
      "requires_postal_code": false,
      "requires_auth": false,
      "supports_proof_of_delivery": false,
      "supports_live_api": true,
      "supports_web_scraping": true
    }
  ]
}
```

---

### 2.3 Carrier Auto-Detection (`GET /api/v1/detect`)

**Query Parameters:**
- `number` (required): Tracking number or barcode.
- `country` (optional): Destination country ISO-2 code (e.g. `ES`, `US`).

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/detect?number=LP00561234567890&country=ES"
```

**Response (200 OK):**
```json
{
  "tracking_number": "LP00561234567890",
  "candidates": [
    {
      "carrier": {
        "slug": "cainiao",
        "name": "Cainiao Global",
        "country": "CN",
        "country_name": "China",
        "type": "cross_border"
      },
      "confidence": 0.95,
      "matched_pattern": "Cainiao / AliExpress standard tracking (LP, CAINIAO, CNESP, UN...CN)",
      "reason": "Matched pattern: Cainiao / AliExpress standard tracking (LP, CAINIAO, CNESP, UN...CN)"
    }
  ]
}
```

---

### 2.4 Track Shipment (`GET /api/v1/track` & `POST /api/v1/track`)

**GET Query Parameters:**
- `number` (required): Tracking barcode.
- `carrier` (optional): Carrier slug hint (`inpost-it`, `seur`, `cainiao`, etc.).
- `postal_code` / `postalCode` (optional): Destination postal code (required by `seur`, `asm-gls-spain`, `inpost`, `inpost-es`).
- `country` (optional): Destination ISO-2 country code.
- `lang` (optional): `en` | `es` (default `en`).
- `mock` / `allow_simulated` (optional): `true` | `1` to permit simulated dev fallback.
- `force_refresh` / `refresh` (optional): `true` | `1` to bypass cache.

**Request Headers (`POST`):**
`Content-Type: application/json`

**Request Body (`POST`):**
```json
{
  "tracking_number": "LP00561234567890",
  "carrier_hint": "cainiao",
  "postal_code": "28001",
  "destination_country": "ES",
  "language": "es",
  "allow_simulated": false,
  "force_refresh": false
}
```

**Response (200 OK):**
```json
{
  "tracking_number": "LP00561234567890",
  "carrier": {
    "slug": "cainiao",
    "name": "Cainiao Global",
    "country": "CN",
    "country_name": "China",
    "type": "cross_border",
    "website": "https://global.cainiao.com",
    "tracking_url": "https://global.cainiao.com/detail.htm?mailNoList=%s"
  },
  "additional_carriers": [
    {
      "slug": "correos-express",
      "name": "Correos Express",
      "country": "ES",
      "country_name": "Spain",
      "type": "express",
      "website": "https://www.correosexpress.com",
      "tracking_url": "https://www.correosexpress.com/web/correosexpress/consultanos?shippingNumber=%s"
    }
  ],
  "last_mile_tracking_number": "6900561234567890",
  "status": "out_for_delivery",
  "status_text": "En reparto",
  "progress": 85,
  "origin": {
    "name": "China",
    "code": "CN"
  },
  "destination": {
    "name": "Spain",
    "code": "ES"
  },
  "events": [
    {
      "date": "2026-11-05T13:00:00Z",
      "status": "out_for_delivery",
      "stage": "last_mile",
      "description": "En reparto - Envío asignado al repartidor para entrega",
      "location": "Barcelona, Spain",
      "carrier_slug": "correos-express",
      "carrier_name": "Correos Express",
      "carrier_index": 1
    },
    {
      "date": "2026-11-04T19:00:00Z",
      "status": "in_transit",
      "stage": "handover",
      "description": "Handed over to local delivery partner for last mile delivery",
      "location": "Coslada Hub, Madrid, Spain",
      "carrier_slug": "cainiao",
      "carrier_name": "Cainiao Global",
      "carrier_index": 0
    }
  ],
  "days_in_transit": 6,
  "from_cache": false,
  "updated_at": "2026-11-05T13:05:00Z"
}
```

---

## 3. ParcelsApp v4 Compatibility Endpoints

`open-parcels` implements drop-in compatibility with the official ParcelsApp API v4 specification.

### 3.1 Create Tracking Request (`POST /trackings`)

**Request Body:**
```json
{
  "language": "es",
  "shipments": [
    {
      "tracking_number": "LP00561234567890",
      "destination_country": "ES"
    }
  ]
}
```

**Response (200 OK):**
```json
{
  "request_id": "req_1793822684451000",
  "status": "completed",
  "done": true,
  "expires_at": "2026-11-05T21:35:00Z",
  "results": [
    {
      "tracking_number": "LP00561234567890",
      "state": "completed",
      "from_cache": false,
      "shipment": {
        "trackingId": "LP00561234567890",
        "status": "out_for_delivery",
        "origin": "China",
        "destination": "Spain",
        "originCode": "CN",
        "destinationCode": "ES",
        "states": [
          {
            "state": "En reparto - Envío asignado al repartidor para entrega",
            "location": "Barcelona, Spain",
            "date": "2026-11-05T13:00:00Z",
            "carrier": 1
          }
        ],
        "services": [
          { "slug": "cainiao", "name": "Cainiao Global" },
          { "slug": "correos-express", "name": "Correos Express" }
        ],
        "detectedCarrier": {
          "slug": "cainiao",
          "name": "Cainiao Global"
        },
        "detected": [0, 1],
        "daysInTransit": 6,
        "attributes": [
          { "l": "origin", "val": "China", "code": "CN" },
          { "l": "destination", "val": "Spain", "code": "ES" }
        ]
      }
    }
  ]
}
```

### 3.2 Read Tracking Result (`GET /trackings/{request_id}`)
Retrieves the completed tracking result stored during the active session.

**Example Request:**
```bash
curl http://localhost:8080/trackings/req_1793822684451000
```

---

## 4. Canonical Errors & HTTP Status Mapping

Errors conform to standardized JSON envelopes:

```json
{
  "error": {
    "code": "POSTAL_CODE_REQUIRED",
    "message": "postal code is required for this carrier"
  }
}
```

### Canonical Domain Error Mapping (`/api/v1/track`, `/trackings`, CLI & MCP)

| Domain Error (`pkg/models`) | HTTP Code | API Error `code` | Meaning & Client Action |
| :--- | :---: | :--- | :--- |
| `ErrPostalCodeRequired` | `422` | `POSTAL_CODE_REQUIRED` | Carrier requires destination `postal_code` (e.g. `seur`, `asm-gls-spain`, `inpost`, `inpost-es`). Prompt user for CP and retry. |
| `ErrShipmentNotFound` | `404` | `SHIPMENT_NOT_FOUND` | Tracking number does not exist upstream or has no events yet. |
| `ErrCarrierNotImplemented` | `501` | `CARRIER_NOT_IMPLEMENTED` | Catalog-only carrier or missing server-side enterprise API credentials (`RequiresAuth`). |
| `ErrCarrierRateLimited` | `429` | `CARRIER_RATE_LIMITED` | Upstream carrier portal throttled the request. Back off and retry. |
| `ErrCarrierBlocked` | `503` | `CARRIER_BLOCKED` | Upstream WAF / CAPTCHA / HTTP 403/429 blocked scraping or rejected auth credentials. |
| `ErrScraperSchemaChanged` | `502` | `SCRAPER_ERROR` *(aka `SCRAPER_SCHEMA_CHANGED`)* | Upstream HTML/JSON structure changed unexpectedly (`SCRAPER_ERROR` in HTTP & MCP responses). |
| `ErrCarrierTemporarilyUnavailable` | `502` | `CARRIER_UNAVAILABLE` | Upstream carrier timeout, 5xx, or transient network error. |

Other request/auth error codes:
- `MISSING_NUMBER` (400): Tracking number parameter was omitted.
- `INVALID_JSON` / `INVALID_REQUEST` (400): JSON payload was malformed.
- `NO_SHIPMENTS` (400): All submitted shipment items were invalid.
- `TRACKING_FAILED` (404): Auto-detection failed or generic tracking error.
- `REQUEST_NOT_FOUND` (404): Async tracking request expired or does not exist.
- `UNAUTHORIZED` (401): Missing or invalid Bearer/API key credential.
- `TOO_MANY_REQUESTS` (429): Client exceeded configured server rate limit (`Retry-After` header included).

---

## 5. Authentication & Rate Limiting

### 5.1 Optional API Key Authentication

By default, the server runs in open mode with no authentication required. When one or more API keys are configured, all API endpoints except `/health` (kept open for Kubernetes/Docker readiness probes) and the static embedded web dashboard (`/` / `/index.html`) require valid credentials. The web dashboard includes a Settings modal to configure an `X-API-Key` locally in the browser.

**Configuration:**
- Environment variables:
  - `OPEN_PARCELS_API_KEY`: Single API key.
  - `OPEN_PARCELS_API_KEYS`: Comma-separated list of valid API keys.
- CLI flag: `--api-key <key1,key2>` (or `-k`).

**Sending Credentials:**
Requests to `/api/v1/*`, `/trackings*`, or `/mcp` can provide a key via either header (validated using constant-time comparison):
- `Authorization: Bearer <token>`
- `X-API-Key: <token>`

```bash
curl -H "Authorization: Bearer my-secret-key" http://localhost:8080/api/v1/carriers
curl -H "X-API-Key: my-secret-key" http://localhost:8080/api/v1/track?number=LP00561234567890
```

Missing or invalid credentials return `401 Unauthorized` with a standard JSON error envelope:
```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or missing API key."
  }
}
```

### 5.2 Rate Limiting

Token-bucket rate limiting can be enabled per client identity (API key when authenticated, or client IP address otherwise). Inactive buckets are periodically evicted to prevent memory leaks.

**Configuration:**
- Environment variables:
  - `OPEN_PARCELS_RATE_LIMIT`: Request rate (e.g., `10`, `10/s`, `120/m`, `3600/h`).
  - `OPEN_PARCELS_RATE_BURST`: Maximum burst allowance (defaults to ceiling of requests/sec).
- CLI flags: `--rate-limit <rate>` and `--rate-burst <n>`.

When the limit is exceeded, the server responds with `429 Too Many Requests` and a `Retry-After` header (in seconds):
```json
{
  "error": {
    "code": "TOO_MANY_REQUESTS",
    "message": "Rate limit exceeded. Try again later."
  }
}
```
