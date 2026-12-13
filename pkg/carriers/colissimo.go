package carriers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"open-parcels/pkg/models"
)

var (
	colissimoBaseURL    = "https://api.laposte.fr"
	colissimoHTTPClient = NewCarrierHTTPClient(DefaultRequestTimeout)
)

// SetColissimoBaseURLForTest overrides the La Poste / Colissimo API base URL in deterministic tests.
func SetColissimoBaseURLForTest(baseURL string) func() {
	orig := colissimoBaseURL
	colissimoBaseURL = strings.TrimRight(baseURL, "/")
	return func() { colissimoBaseURL = orig }
}

// SetColissimoHTTPClientForTest overrides the HTTP client for Colissimo / La Poste in deterministic tests.
func SetColissimoHTTPClientForTest(client *http.Client) func() {
	orig := colissimoHTTPClient
	colissimoHTTPClient = client
	return func() { colissimoHTTPClient = orig }
}

// ColissimoCarrier implements live tracking via La Poste / Colissimo Suivi v2 REST API.
type ColissimoCarrier struct {
	BaseCarrier
}

// NewColissimoCarrier constructs a configured Colissimo / La Poste adapter.
func NewColissimoCarrier() *ColissimoCarrier {
	bc := NewBaseCarrier(
		"colissimo",
		"Colissimo / La Poste",
		"FR",
		"France",
		models.CarrierTypePostal,
		"https://www.laposte.fr",
		"https://www.laposte.fr/outils/suivre-vos-envois?code=%s",
	)
	bc.SetCapabilities(CarrierCapabilities{
		RequiresAuth:    true,
		SupportsLiveAPI: true,
	})
	return &ColissimoCarrier{
		BaseCarrier: bc,
	}
}

// HasLiveTracking signals that Colissimo / La Poste connects to an external tracking API.
func (c *ColissimoCarrier) HasLiveTracking() bool {
	return true
}

type laposteTimelineStep struct {
	ID        int    `json:"id"`
	ShortLabel string `json:"shortLabel"`
	LongLabel string `json:"longLabel"`
	Date      string `json:"date"`
	Country   string `json:"country"`
	Status    bool   `json:"status"`
	Type      int    `json:"type"`
}

type laposteEvent struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Date  string `json:"date"`
	Site  string `json:"site,omitempty"`
}

type laposteContextData struct {
	OriginCountry  string `json:"originCountry"`
	ArrivalCountry string `json:"arrivalCountry"`
	DeliveryChoice struct {
		DeliveryChoice int `json:"deliveryChoice"`
	} `json:"deliveryChoice"`
}

type laposteShipment struct {
	IDShip       string                `json:"idShip"`
	URLDetail    string                `json:"urlDetail"`
	Holder       int                   `json:"holder"`
	Product      string                `json:"product"`
	IsFinal      bool                  `json:"isFinal"`
	EntryDate    string                `json:"entryDate"`
	DeliveryDate string                `json:"deliveryDate"`
	Timeline     []laposteTimelineStep `json:"timeline"`
	Event        []laposteEvent        `json:"event"`
	ContextData  laposteContextData    `json:"contextData"`
}

type laposteResponse struct {
	Lang       string           `json:"lang"`
	Scope      string           `json:"scope"`
	ReturnCode int              `json:"returnCode"`
	ReturnMsg  string           `json:"returnMessage"`
	Code       string           `json:"code"`
	Message    string           `json:"message"`
	Shipment   *laposteShipment `json:"shipment"`
}

func resolveLaPosteAPIKey() string {
	for _, slug := range []string{"laposte", "colissimo", "la-poste"} {
		creds := GetCarrierCredentials(slug)
		if creds.APIKey != "" {
			return creds.APIKey
		}
	}
	return ""
}

func parseColissimoDate(raw string) time.Time {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, clean); err == nil {
			return t.UTC()
		}
	}
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		loc = time.UTC
	}
	for _, layout := range []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"02/01/2006 15:04:05",
		"02/01/2006",
	} {
		if t, err := time.ParseInLocation(layout, clean, loc); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func normalizeColissimoEvent(code, label string, isFinal bool) (models.Status, models.Stage) {
	upperCode := strings.ToUpper(strings.TrimSpace(code))
	upperLabel := strings.ToUpper(strings.TrimSpace(label))

	switch {
	case strings.HasPrefix(upperCode, "DI1") || strings.HasPrefix(upperCode, "DI2") ||
		strings.Contains(upperLabel, "LIVR") && !strings.Contains(upperLabel, "COURS DE LIVRAISON") && !strings.Contains(upperLabel, "PRÊT") && !strings.Contains(upperLabel, "ERREUR") && !strings.Contains(upperLabel, "ECHEC") ||
		strings.Contains(upperLabel, "DELIVERED") || strings.Contains(upperLabel, "ENTREGADO"):
		return models.StatusDelivered, models.StageDelivery
	case strings.HasPrefix(upperCode, "MD2") || strings.HasPrefix(upperCode, "DR1") ||
		strings.Contains(upperLabel, "COURS DE LIVRAISON") || strings.Contains(upperLabel, "OUT FOR DELIVERY") || strings.Contains(upperLabel, "EN REPARTO"):
		return models.StatusOutForDelivery, models.StageLastMile
	case strings.HasPrefix(upperCode, "RE1") || strings.HasPrefix(upperCode, "ND1") || strings.HasPrefix(upperCode, "PB") ||
		strings.Contains(upperLabel, "AVISÉ") || strings.Contains(upperLabel, "RETOUR") || strings.Contains(upperLabel, "ANOMAL") || strings.Contains(upperLabel, "EXCEPTION") || strings.Contains(upperLabel, "FAILED"):
		return models.StatusFailedAttempt, models.StageException
	case strings.HasPrefix(upperCode, "DO1") || strings.HasPrefix(upperCode, "DO2") || strings.Contains(upperLabel, "DOUAN") || strings.Contains(upperLabel, "CUSTOMS"):
		return models.StatusInTransit, models.StageCustoms
	case strings.HasPrefix(upperCode, "PC2") || strings.Contains(upperLabel, "PRIS EN CHARGE") || strings.Contains(upperLabel, "PICKED UP"):
		return models.StatusInTransit, models.StagePickedUp
	case strings.HasPrefix(upperCode, "PR1") || strings.HasPrefix(upperCode, "DR1") && strings.Contains(upperLabel, "PRÊT") ||
		strings.Contains(upperLabel, "PRÊT À ÊTRE EXPÉDIÉ") || strings.Contains(upperLabel, "PRE-ADVISED") || strings.Contains(upperLabel, "INFO RECEIVED"):
		return models.StatusInfoReceived, models.StageCreated
	case isFinal && upperCode == "" && strings.Contains(upperLabel, "DISTRIBU"):
		return models.StatusDelivered, models.StageDelivery
	default:
		return models.StatusInTransit, models.StageTransit
	}
}

func colissimoProgress(status models.Status) int {
	switch status {
	case models.StatusDelivered:
		return 100
	case models.StatusOutForDelivery:
		return 85
	case models.StatusFailedAttempt, models.StatusException:
		return 75
	case models.StatusInTransit:
		return 55
	case models.StatusInfoReceived:
		return 20
	default:
		return 10
	}
}

func resolveColissimoStatusText(status models.Status, lang string) string {
	isES := strings.HasPrefix(strings.ToLower(lang), "es")
	switch status {
	case models.StatusDelivered:
		if isES {
			return "Entregado"
		}
		return "Delivered"
	case models.StatusOutForDelivery:
		if isES {
			return "En reparto"
		}
		return "Out for delivery"
	case models.StatusInfoReceived:
		if isES {
			return "Información recibida"
		}
		return "Info received"
	case models.StatusFailedAttempt:
		if isES {
			return "Intento de entrega fallido / Incidencia"
		}
		return "Delivery exception / Failed attempt"
	case models.StatusInTransit:
		if isES {
			return "En tránsito"
		}
		return "In transit"
	default:
		if isES {
			return "Pendiente"
		}
		return "Pending"
	}
}

func colissimoLangCode(lang string) string {
	lower := strings.ToLower(strings.TrimSpace(lang))
	switch {
	case strings.HasPrefix(lower, "es"):
		return "es_ES"
	case strings.HasPrefix(lower, "fr"):
		return "fr_FR"
	default:
		return "en_GB"
	}
}

// Track queries La Poste / Colissimo Suivi v2 REST API for shipment milestones.
func (c *ColissimoCarrier) Track(ctx context.Context, trackingNumber string, opts models.TrackOptions) (*models.Shipment, error) {
	cleanNum := strings.TrimSpace(trackingNumber)
	if cleanNum == "" {
		return nil, models.ErrShipmentNotFound
	}

	apiKey := resolveLaPosteAPIKey()
	if apiKey == "" {
		if !opts.AllowSimulated {
			return nil, fmt.Errorf("%w: La Poste / Colissimo API requires authentication, set LAPOSTE_API_KEY or COLISSIMO_API_KEY", models.ErrCarrierNotImplemented)
		}
		return c.generateSimulatedShipment(cleanNum, opts), nil
	}

	endpoint := fmt.Sprintf("%s/suivi/v2/idships/%s?lang=%s",
		colissimoBaseURL,
		url.PathEscape(cleanNum),
		url.QueryEscape(colissimoLangCode(opts.Language)),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Okapi-Key", apiKey)
	req.Header.Set("User-Agent", ResolveUserAgent())

	resp, err := colissimoHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", models.ErrCarrierTemporarilyUnavailable, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%w: failed to read response body: %v", models.ErrCarrierTemporarilyUnavailable, err)
	}

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("%w: La Poste API rejected credentials (HTTP 401)", models.ErrCarrierBlocked)
		}
		return nil, classifyScraperHTTPStatus(resp.StatusCode, body, resp.Header, c.Name())
	}

	if looksLikeHTML(body) {
		if isWAFChallenge(resp.StatusCode, body, resp.Header) {
			return nil, fmt.Errorf("%w: La Poste / Colissimo returned WAF HTML challenge", models.ErrCarrierBlocked)
		}
		return nil, fmt.Errorf("%w: La Poste / Colissimo returned HTML instead of JSON", models.ErrScraperSchemaChanged)
	}

	var rawMap map[string]any
	if err := json.Unmarshal(body, &rawMap); err != nil {
		return nil, fmt.Errorf("%w: invalid JSON from La Poste API: %v", models.ErrScraperSchemaChanged, err)
	}
	if !hasAnyJSONKey(rawMap, "shipment", "returnCode", "code") {
		return nil, fmt.Errorf("%w: missing expected keys in La Poste API payload", models.ErrScraperSchemaChanged)
	}

	var parsed laposteResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("%w: failed decoding La Poste response: %v", models.ErrScraperSchemaChanged, err)
	}

	if parsed.ReturnCode == http.StatusNotFound || strings.EqualFold(parsed.Code, "RESOURCE_NOT_FOUND") {
		return nil, models.ErrShipmentNotFound
	}
	if parsed.Shipment == nil {
		if parsed.ReturnCode >= 400 {
			return nil, fmt.Errorf("%w: %s", models.ErrCarrierTemporarilyUnavailable, parsed.ReturnMsg)
		}
		return nil, fmt.Errorf("%w: missing shipment object in La Poste payload", models.ErrScraperSchemaChanged)
	}

	shp := parsed.Shipment
	var events []models.TrackingEvent

	for _, ev := range shp.Event {
		evTime := parseColissimoDate(ev.Date)
		if evTime.IsZero() {
			evTime = time.Now().UTC()
		}
		st, stage := normalizeColissimoEvent(ev.Code, ev.Label, shp.IsFinal)
		loc := strings.TrimSpace(ev.Site)
		if loc == "" && shp.ContextData.ArrivalCountry != "" && st == models.StatusDelivered {
			loc = shp.ContextData.ArrivalCountry
		}
		events = append(events, models.TrackingEvent{
			Date:        evTime,
			RawDate:     ev.Date,
			Status:      st,
			Stage:       stage,
			Description: strings.TrimSpace(ev.Label),
			Location:    loc,
			CarrierSlug: c.Slug(),
			CarrierName: c.Name(),
			EventCode:   ev.Code,
		})
	}

	// Fallback to timeline steps if event slice is empty
	if len(events) == 0 {
		for _, step := range shp.Timeline {
			if !step.Status && strings.TrimSpace(step.Date) == "" {
				continue
			}
			evTime := parseColissimoDate(step.Date)
			if evTime.IsZero() {
				evTime = time.Now().UTC()
			}
			desc := strings.TrimSpace(step.LongLabel)
			if desc == "" {
				desc = strings.TrimSpace(step.ShortLabel)
			}
			st, stage := normalizeColissimoEvent("", desc, shp.IsFinal)
			events = append(events, models.TrackingEvent{
				Date:        evTime,
				RawDate:     step.Date,
				Status:      st,
				Stage:       stage,
				Description: desc,
				Location:    strings.TrimSpace(step.Country),
				CarrierSlug: c.Slug(),
				CarrierName: c.Name(),
			})
		}
	}

	if len(events) == 0 {
		return nil, models.ErrShipmentNotFound
	}

	// Sort newest-first
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Date.After(events[j].Date)
	})

	latest := events[0]
	overallStatus := latest.Status
	if shp.IsFinal && overallStatus != models.StatusFailedAttempt && overallStatus != models.StatusException {
		overallStatus = models.StatusDelivered
	}

	progress := colissimoProgress(overallStatus)
	var deliveredAt *time.Time
	if overallStatus == models.StatusDelivered {
		if dt := parseColissimoDate(shp.DeliveryDate); !dt.IsZero() {
			deliveredAt = &dt
		} else {
			t := latest.Date
			deliveredAt = &t
		}
	}

	originCode := strings.ToUpper(strings.TrimSpace(shp.ContextData.OriginCountry))
	if originCode == "" {
		originCode = "FR"
	}
	originInfo := models.CountryInfo{Code: originCode, Name: originCode}
	if originCode == "FR" {
		originInfo.Name = "France"
	}

	destCode := strings.ToUpper(strings.TrimSpace(shp.ContextData.ArrivalCountry))
	destInfo := models.CountryInfo{Code: destCode, Name: destCode}
	if destCode == "FR" {
		destInfo.Name = "France"
	} else if destCode == "ES" {
		destInfo.Name = "Spain"
	}

	oldest := events[len(events)-1]
	daysInTransit := int(latest.Date.Sub(oldest.Date).Hours() / 24)
	if daysInTransit < 0 {
		daysInTransit = 0
	}

	trackingID := strings.TrimSpace(shp.IDShip)
	if trackingID == "" {
		trackingID = cleanNum
	}

	return &models.Shipment{
		TrackingNumber: trackingID,
		Carrier:        c.Info(),
		Origin:         originInfo,
		Destination:    destInfo,
		DeliveredAt:    deliveredAt,
		Status:         overallStatus,
		StatusText:     resolveColissimoStatusText(overallStatus, opts.Language),
		Progress:       progress,
		DaysInTransit:  daysInTransit,
		ServiceType:    strings.TrimSpace(shp.Product),
		Events:         events,
		UpdatedAt:      time.Now().UTC(),
	}, nil
}

func (c *ColissimoCarrier) generateSimulatedShipment(trackingNumber string, opts models.TrackOptions) *models.Shipment {
	now := time.Now().UTC()
	events := []models.TrackingEvent{
		{
			Date:        now.Add(-3 * time.Hour),
			Description: "Votre colis est en cours de livraison",
			Location:    "Centre de distribution, France",
			CarrierSlug: c.Slug(),
			CarrierName: c.Name(),
			Status:      models.StatusOutForDelivery,
			Stage:       models.StageLastMile,
		},
		{
			Date:        now.Add(-20 * time.Hour),
			Description: "Votre colis est en transit sur notre réseau",
			Location:    "Plateforme Briarde, France",
			CarrierSlug: c.Slug(),
			CarrierName: c.Name(),
			Status:      models.StatusInTransit,
			Stage:       models.StageTransit,
		},
		{
			Date:        now.Add(-36 * time.Hour),
			Description: "Votre colis est prêt à être expédié, il n'est pas encore pris en charge par La Poste",
			Location:    "Plateforme Paris, France",
			CarrierSlug: c.Slug(),
			CarrierName: c.Name(),
			Status:      models.StatusInfoReceived,
			Stage:       models.StageCreated,
		},
	}

	return &models.Shipment{
		TrackingNumber: trackingNumber,
		Carrier:        c.Info(),
		Origin: models.CountryInfo{
			Name: "France",
			Code: "FR",
		},
		Status:        models.StatusOutForDelivery,
		StatusText:    resolveColissimoStatusText(models.StatusOutForDelivery, opts.Language),
		Progress:      85,
		DaysInTransit: 1,
		Events:        events,
		UpdatedAt:     now,
	}
}
