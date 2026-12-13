package carriers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"open-parcels/pkg/models"
)

func TestMobileParity_InPostItalyHubLocationsPreserved(t *testing.T) {
	shipxData, err := LoadFixture("inpost_italy_shipx.json")
	if err != nil {
		t.Fatalf("failed to load inpost_italy_shipx.json: %v", err)
	}
	teardown := SetInPostItalyHTTPClientForTest(NewFixtureClient(http.StatusOK, shipxData, "application/json"))
	defer teardown()

	c := NewInPostItalyCarrier()
	shp, err := c.Track(context.Background(), "75616714", models.TrackOptions{Language: "en"})
	if err != nil {
		t.Fatalf("expected InPost.it shipx fixture to parse cleanly, got %v", err)
	}
	if len(shp.Events) == 0 {
		t.Fatalf("expected non-empty events from InPost.it fixture")
	}

	var locations []string
	for _, ev := range shp.Events {
		if strings.TrimSpace(ev.Location) != "" {
			locations = append(locations, ev.Location)
		}
	}
	if len(locations) == 0 {
		t.Errorf("expected at least one populated hub location on InPost.it events")
	}
}

func TestMobileParity_SEURAndGLSPostalCodeEnforcement(t *testing.T) {
	seur := NewSEURCarrier()
	_, err := seur.Track(context.Background(), "12345678901234", models.TrackOptions{})
	if !errors.Is(err, models.ErrPostalCodeRequired) {
		t.Errorf("SEUR without postal code: expected ErrPostalCodeRequired, got %v", err)
	}

	gls := NewGLSSpainCarrier()
	_, err = gls.Track(context.Background(), "000012345678", models.TrackOptions{})
	if !errors.Is(err, models.ErrPostalCodeRequired) {
		t.Errorf("GLS Spain without postal code: expected ErrPostalCodeRequired, got %v", err)
	}
}

func TestMobileParity_SpanishAndCrossBorderDeterministicFixtures(t *testing.T) {
	t.Run("MRW delivered", func(t *testing.T) {
		data, err := LoadFixture("mrw_delivered.json")
		if err != nil {
			t.Fatalf("load fixture: %v", err)
		}
		teardown := SetMRWHTTPClientForTest(NewFixtureClient(http.StatusOK, data, "application/json"))
		defer teardown()
		shp, err := NewMRWCarrier().Track(context.Background(), "012345678901", models.TrackOptions{})
		if err != nil || shp.Status != models.StatusDelivered {
			t.Fatalf("MRW delivered regression failed: err=%v status=%v", err, shp)
		}
	})

	t.Run("Nacex delivered", func(t *testing.T) {
		data, err := LoadFixture("nacex_delivered.json")
		if err != nil {
			t.Fatalf("load fixture: %v", err)
		}
		teardown := SetNacexHTTPClientForTest(NewFixtureClient(http.StatusOK, data, "application/json"))
		defer teardown()
		shp, err := NewNacexCarrier().Track(context.Background(), "2801/12345678", models.TrackOptions{})
		if err != nil || shp.Status != models.StatusDelivered {
			t.Fatalf("Nacex delivered regression failed: err=%v status=%v", err, shp)
		}
	})

	t.Run("CTT Express delivered", func(t *testing.T) {
		data, err := LoadFixture("ctt_delivered.json")
		if err != nil {
			t.Fatalf("load fixture: %v", err)
		}
		teardown := SetCTTExpressHTTPClientForTest(NewFixtureClient(http.StatusOK, data, "application/json"))
		defer teardown()
		shp, err := NewCTTExpressCarrier().Track(context.Background(), "0028700000000000000000", models.TrackOptions{})
		if err != nil || shp.Status != models.StatusDelivered {
			t.Fatalf("CTT Express delivered regression failed: err=%v status=%v", err, shp)
		}
	})

	t.Run("YunExpress delivered", func(t *testing.T) {
		data, err := LoadFixture("yunexpress_delivered.json")
		if err != nil {
			t.Fatalf("load fixture: %v", err)
		}
		teardown := SetYunExpressHTTPClientForTest(NewFixtureClient(http.StatusOK, data, "application/json"))
		defer teardown()
		shp, err := NewYunExpressCarrier().Track(context.Background(), "YT2401234567890123", models.TrackOptions{})
		if err != nil || shp.Status != models.StatusDelivered {
			t.Fatalf("YunExpress delivered regression failed: err=%v status=%v", err, shp)
		}
	})
}
