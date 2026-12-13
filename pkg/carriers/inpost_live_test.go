//go:build integration

package carriers

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"open-parcels/pkg/models"
)

func assertInPost75616714(t *testing.T, label string, shipment *models.Shipment) {
	t.Helper()

	switch shipment.Status {
	case models.StatusDelivered:
		if shipment.DeliveredAt == nil {
			t.Errorf("%s: expected non-nil DeliveredAt for delivered parcel", label)
		}
		if strings.TrimSpace(shipment.StatusText) == "" {
			t.Errorf("%s: expected non-empty StatusText for delivered parcel", label)
		}
	case models.StatusInTransit:
		if shipment.DeliveredAt != nil {
			t.Errorf("%s: expected DeliveredAt nil for in-transit parcel, got %v", label, shipment.DeliveredAt)
		}
	default:
		t.Errorf("%s: expected status %s or %s, got %s", label, models.StatusDelivered, models.StatusInTransit, shipment.Status)
	}

	if len(shipment.Events) < 4 {
		t.Fatalf("%s: expected at least 4 tracking events, got %d", label, len(shipment.Events))
	}

	foundOriginEvent := false
	foundLogisticsCenterEvent := false
	for _, ev := range shipment.Events {
		if ev.Date.Format("2006-01-02") == "2026-11-06" &&
			(strings.Contains(ev.Description, "registrado informáticamente") || strings.Contains(strings.ToLower(ev.Description), "registrat") || ev.Stage == models.StageCreated) {
			foundOriginEvent = true
		}
		if ev.EventCode == "MMD.1001" && ev.Status == models.StatusInTransit {
			foundLogisticsCenterEvent = true
		}
	}

	if !foundOriginEvent {
		t.Errorf("%s: did not find expected 2026-11-06 origin event in events: %+v", label, shipment.Events)
	}
	if !foundLogisticsCenterEvent {
		t.Errorf("%s: did not find expected MMD.1001 in-transit event in events: %+v", label, shipment.Events)
	}

	if shipment.Origin.Name == "" {
		t.Errorf("%s: expected non-empty Origin.Name, got empty", label)
	}
	if shipment.Destination.Code != "ES" || shipment.Destination.Name == "" {
		t.Errorf("%s: expected Destination Spain (ES), got %q (%q)", label, shipment.Destination.Name, shipment.Destination.Code)
	}
}

func TestInPostLiveTracking(t *testing.T) {
	c := NewInPostCarrier()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	shipment, err := c.Track(ctx, "75616714", models.TrackOptions{
		PostalCode:     "47140",
		AllowSimulated: false,
	})
	if err != nil {
		if errors.Is(err, models.ErrShipmentNotFound) {
			t.Skipf("skipping inpost live assertions: historical parcel 75616714 expired upstream: %v", err)
		}
		if errors.Is(err, models.ErrCarrierBlocked) {
			t.Skipf("skipping inpost live check: blocked by upstream WAF/anti-bot from runner IP (%v)", err)
		}
		t.Fatalf("live tracking failed for 75616714: %v", err)
	}
	assertInPost75616714(t, "inpost", shipment)

	// Verify InPost Spain variant
	cSpain := NewInPostSpainCarrier()
	shipmentSpain, errSpain := cSpain.Track(ctx, "75616714", models.TrackOptions{
		PostalCode:     "47140",
		AllowSimulated: false,
	})
	if errSpain != nil {
		if errors.Is(errSpain, models.ErrCarrierBlocked) {
			t.Skipf("skipping inpost-es live check: blocked by upstream WAF/anti-bot from runner IP (%v)", errSpain)
		}
		t.Fatalf("live tracking failed for inpost-es: %v", errSpain)
	}
	if shipmentSpain.Carrier.Slug != "inpost-es" {
		t.Errorf("expected carrier slug inpost-es, got %s", shipmentSpain.Carrier.Slug)
	}
	assertInPost75616714(t, "inpost-es", shipmentSpain)

	// Verify InPost Italy variant (inpost-it)
	cItaly := NewInPostItalyCarrier()
	shipmentItaly, errItaly := cItaly.Track(ctx, "75616714", models.TrackOptions{
		AllowSimulated: false,
	})
	if errItaly != nil {
		if errors.Is(errItaly, models.ErrCarrierBlocked) {
			t.Skipf("skipping inpost-it live check: blocked by upstream WAF/anti-bot from runner IP (%v)", errItaly)
		}
		t.Fatalf("live tracking failed for inpost-it: %v", errItaly)
	}
	if shipmentItaly.Origin.Code != "IT" || shipmentItaly.Origin.Name == "" {
		t.Errorf("expected InPost Italy Origin (IT), got %q (%q)", shipmentItaly.Origin.Name, shipmentItaly.Origin.Code)
	}
	assertInPost75616714(t, "inpost-it", shipmentItaly)
}
