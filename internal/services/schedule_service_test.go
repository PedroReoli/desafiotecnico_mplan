package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
)

func TestGetDailySchedule_TimezonesAndValidation(t *testing.T) {
	// Viagem CBA (UTC-4) -> GYN (UTC-3):
	// Partida local 2026-12-01T20:00:00 em CBA = 2026-12-02T00:00:00Z (data UTC é 02/12, mas data local origem é 01/12!)
	// Chegada local 2026-12-02T11:00:00 em GYN = 2026-12-02T14:00:00Z
	depUTC := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	arrUTC := time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC)
	drv := "12345"
	veh := "40512"

	reader := func(_ context.Context, garageCode, dateStr string) ([]domain.ScheduleTrip, error) {
		if garageCode != "GAR01" {
			return nil, domain.NewAppError(domain.ErrNotFound, "garage_not_found", "não encontrada", nil)
		}
		if dateStr == "2026-12-01" {
			return []domain.ScheduleTrip{
				{
					Trip: domain.Trip{
						ID:                 1,
						ExternalID:         "V20261201001",
						GarageCode:         "GAR01",
						LineCode:           "L1020",
						OriginCode:         "CBA",
						DestinationCode:    "GYN",
						DepartureAt:        depUTC,
						ArrivalAt:          arrUTC,
						Status:             domain.TripStatusScheduled,
						DriverRegistration: &drv,
						VehiclePrefix:      &veh,
					},
					OriginTimezone:      "America/Cuiaba",
					DestinationTimezone: "America/Sao_Paulo",
				},
			}, nil
		}
		return nil, nil
	}

	svc := NewScheduleServiceWithReader(reader, func() time.Time { return time.Now().UTC() })
	ctx := context.Background()

	// Data inválida -> 422
	_, err := svc.GetDailySchedule(ctx, "GAR01", "2026-13-01")
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("esperava ErrValidation para data inválida, obtido: %v", err)
	}

	// Data válida 2026-12-01 -> retorna viagem formatada nos fusos locais de origem e destino
	resp, err := svc.GetDailySchedule(ctx, "GAR01", "2026-12-01")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(resp.Trips) != 1 {
		t.Fatalf("esperava 1 viagem, obtido %d", len(resp.Trips))
	}
	got := resp.Trips[0]
	if got.Departure != "2026-12-01T20:00:00" {
		t.Fatalf("esperava partida local 2026-12-01T20:00:00, obtido %s", got.Departure)
	}
	if got.Arrival != "2026-12-02T11:00:00" {
		t.Fatalf("esperava chegada local 2026-12-02T11:00:00, obtido %s", got.Arrival)
	}
}
