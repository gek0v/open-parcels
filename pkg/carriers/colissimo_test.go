package carriers

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"

	"open-parcels/pkg/models"
)

func TestColissimoDeliveredFixture(t *testing.T) {
	fixtureData, err := LoadFixture("colissimo_delivered.json")
	if err != nil {
		t.Fatalf("failed to load fixture: %v", err)
	}
	teardown := SetColissimoHTTPClientForTest(NewFixtureClient(http.StatusOK, fixtureData, "application/json"))
	defer teardown()

	os.Setenv("LAPOSTE_API_KEY", "test-laposte-key")
	defer os.Unsetenv("LAPOSTE_API_KEY")

	c := NewColissimoCarrier()
	if !c.HasLiveTracking() {
		t.Errorf("expected ColissimoCarrier.HasLiveTracking() == true")
	}
	caps := c.Capabilities()
	if !caps.RequiresAuth || !caps.SupportsLiveAPI {
		t.Errorf("expected RequiresAuth=true and SupportsLiveAPI=true, got %+v", caps)
	}

	shipment, err := c.Track(context.Background(), "6A12345678901", models.TrackOptions{
		Language: "en",
	})
	if err != nil {
		t.Fatalf("unexpected error tracking colissimo delivered fixture: %v", err)
	}

	if shipment.TrackingNumber != "6A12345678901" {
		t.Errorf("expected tracking number 6A12345678901, got %s", shipment.TrackingNumber)
	}
	if shipment.Status != models.StatusDelivered {
		t.Errorf("expected StatusDelivered, got %s", shipment.Status)
	}
	if shipment.Progress != 100 {
		t.Errorf("expected Progress 100, got %d", shipment.Progress)
	}
	if shipment.DeliveredAt == nil {
		t.Errorf("expected DeliveredAt to be populated")
	}
	if shipment.Origin.Code != "FR" || shipment.Destination.Code != "ES" {
		t.Errorf("expected FR -> ES route, got %s -> %s", shipment.Origin.Code, shipment.Destination.Code)
	}
	if len(shipment.Events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(shipment.Events))
	}
	if shipment.Events[0].Location != "Madrid, ES" {
		t.Errorf("expected latest event location 'Madrid, ES', got %q", shipment.Events[0].Location)
	}
}

func TestColissimoOutForDeliveryFixture(t *testing.T) {
	fixtureData, err := LoadFixture("colissimo_intransit.json")
	if err != nil {
		t.Fatalf("failed to load fixture: %v", err)
	}
	teardown := SetColissimoHTTPClientForTest(NewFixtureClient(http.StatusOK, fixtureData, "application/json"))
	defer teardown()

	os.Setenv("COLISSIMO_API_KEY", "test-colissimo-key")
	defer os.Unsetenv("COLISSIMO_API_KEY")

	c := NewColissimoCarrier()
	shipment, err := c.Track(context.Background(), "CB123456789FR", models.TrackOptions{
		Language: "es",
	})
	if err != nil {
		t.Fatalf("unexpected error tracking colissimo intransit fixture: %v", err)
	}

	if shipment.Status != models.StatusOutForDelivery {
		t.Errorf("expected StatusOutForDelivery, got %s", shipment.Status)
	}
	if shipment.Progress != 85 {
		t.Errorf("expected Progress 85, got %d", shipment.Progress)
	}
	if len(shipment.Events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(shipment.Events))
	}
	if shipment.StatusText != "En reparto" {
		t.Errorf("expected Spanish StatusText 'En reparto', got %q", shipment.StatusText)
	}
}

func TestColissimoNotFoundAndWAFBlocked(t *testing.T) {
	os.Setenv("LAPOSTE_API_KEY", "test-laposte-key")
	defer os.Unsetenv("LAPOSTE_API_KEY")

	c := NewColissimoCarrier()

	// Not found fixture
	notFoundData, err := LoadFixture("colissimo_not_found.json")
	if err != nil {
		t.Fatalf("failed to load fixture: %v", err)
	}
	teardownNF := SetColissimoHTTPClientForTest(NewFixtureClient(http.StatusOK, notFoundData, "application/json"))
	_, err = c.Track(context.Background(), "6A00000000000", models.TrackOptions{})
	teardownNF()
	if !errors.Is(err, models.ErrShipmentNotFound) {
		t.Errorf("expected ErrShipmentNotFound, got %v", err)
	}

	// WAF 403 fixture
	wafData, err := LoadFixture("colissimo_waf_blocked.html")
	if err != nil {
		t.Fatalf("failed to load waf fixture: %v", err)
	}
	teardownWAF := SetColissimoHTTPClientForTest(NewFixtureClient(http.StatusForbidden, wafData, "text/html"))
	_, err = c.Track(context.Background(), "6A12345678901", models.TrackOptions{})
	teardownWAF()
	if !errors.Is(err, models.ErrCarrierBlocked) {
		t.Errorf("expected ErrCarrierBlocked, got %v", err)
	}
}

func TestColissimoMissingAuthAndRegistryAliases(t *testing.T) {
	for _, k := range []string{"LAPOSTE_API_KEY", "LAPOSTE_KEY", "OPEN_PARCELS_LAPOSTE_KEY", "OPEN_PARCELS_LAPOSTE_API_KEY", "COLISSIMO_API_KEY", "OPEN_PARCELS_COLISSIMO_KEY"} {
		os.Unsetenv(k)
	}

	c := NewColissimoCarrier()
	_, err := c.Track(context.Background(), "6A12345678901", models.TrackOptions{})
	if !errors.Is(err, models.ErrCarrierNotImplemented) {
		t.Errorf("expected ErrCarrierNotImplemented when auth key is missing, got %v", err)
	}

	// AllowSimulated fallback works when explicitly requested
	sim, err := c.Track(context.Background(), "6A12345678901", models.TrackOptions{AllowSimulated: true})
	if err != nil {
		t.Fatalf("expected AllowSimulated fallback to succeed, got %v", err)
	}
	if len(sim.Events) == 0 {
		t.Errorf("expected simulated events")
	}

	// Verify registry aliases resolve to live Colissimo adapter
	reg := GetRegistry()
	for _, alias := range []string{"colissimo", "la-poste", "laposte"} {
		got, ok := reg.Get(alias)
		if !ok || !HasLiveTracking(got) {
			t.Errorf("expected registry alias %q to resolve to live Colissimo adapter", alias)
		}
	}
}
