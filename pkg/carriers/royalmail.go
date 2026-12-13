package carriers

import (
	"context"
	"time"

	"open-parcels/pkg/models"
)

type RoyalMailCarrier struct {
	BaseCarrier
}

func NewRoyalMailCarrier() *RoyalMailCarrier {
	return &RoyalMailCarrier{
		BaseCarrier: NewBaseCarrier(
			"royal-mail",
			"Royal Mail",
			"GB",
			"United Kingdom",
			models.CarrierTypePostal,
			"https://www.royalmail.com",
			"https://www.royalmail.com/track-your-item#/tracking-results/%s",
		),
	}
}

func (c *RoyalMailCarrier) Track(ctx context.Context, trackingNumber string, opts models.TrackOptions) (*models.Shipment, error) {
	now := time.Now()
	events := []models.TrackingEvent{
		{
			Date:        now.Add(-40 * time.Hour),
			Description: "Sender preparing item",
			Location:    "London, United Kingdom",
			CarrierSlug: c.Slug(),
			CarrierName: c.Name(),
			Status:      models.StatusInfoReceived,
			Stage:       models.StageCreated,
		},
		{
			Date:        now.Add(-24 * time.Hour),
			Description: "Item Received at Heathrow Worldwide DC",
			Location:    "Heathrow DC, United Kingdom",
			CarrierSlug: c.Slug(),
			CarrierName: c.Name(),
			Status:      models.StatusInTransit,
			Stage:       models.StageTransit,
		},
		{
			Date:        now.Add(-3 * time.Hour),
			Description: "Due to be delivered today by Royal Mail Postie",
			Location:    "Local Delivery Office, United Kingdom",
			CarrierSlug: c.Slug(),
			CarrierName: c.Name(),
			Status:      models.StatusOutForDelivery,
			Stage:       models.StageLastMile,
		},
	}

	return &models.Shipment{
		TrackingNumber: trackingNumber,
		Carrier:        c.Info(),
		Origin: models.CountryInfo{
			Name: "United Kingdom",
			Code: "GB",
		},
		Status:        models.StatusOutForDelivery,
		StatusText:    "Out for delivery today",
		Progress:      85,
		DaysInTransit: 2,
		Events:        events,
		UpdatedAt:     time.Now(),
	}, nil
}
