package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
	"github.com/mplan/escala-viagens/internal/repositories"
)

// DailyScheduleTripDTO representa uma viagem na resposta da escala diária.
type DailyScheduleTripDTO struct {
	TripID              int64             `json:"trip_id"`
	ExternalID          string            `json:"external_id"`
	LineCode            string            `json:"line_code"`
	Origin              string            `json:"origin"`
	OriginTimezone      string            `json:"origin_timezone"`
	Destination         string            `json:"destination"`
	DestinationTimezone string            `json:"destination_timezone"`
	Departure           string            `json:"departure"`
	Arrival             string            `json:"arrival"`
	Status              domain.TripStatus `json:"status"`
	DriverRegistration  *string           `json:"driver_registration"`
	VehiclePrefix       *string           `json:"vehicle_prefix"`
}

// DailyScheduleResponse representa a resposta de GET /garages/{code}/daily-schedule.
type DailyScheduleResponse struct {
	GarageCode string                 `json:"garage_code"`
	Date       string                 `json:"date"`
	Trips      []DailyScheduleTripDTO `json:"trips"`
}

// ScheduleReader define a leitura consistente de escala diária por garagem e data civil da origem.
type ScheduleReader func(ctx context.Context, garageCode, dateStr string) ([]domain.ScheduleTrip, error)

// ScheduleService coordena consulta de escala diária e exportação.
type ScheduleService struct {
	readSchedule ScheduleReader
	nowUTC       func() time.Time
}

// NewScheduleService cria um ScheduleService conectado ao TripRepository.
func NewScheduleService(repo *repositories.TripRepository) *ScheduleService {
	return NewScheduleServiceWithReader(repo.ListDailyScheduleTrips, func() time.Time {
		return time.Now().UTC()
	})
}

// NewScheduleServiceWithReader permite injetar leitor e relógio em testes unitários.
func NewScheduleServiceWithReader(reader ScheduleReader, nowUTC func() time.Time) *ScheduleService {
	return &ScheduleService{
		readSchedule: reader,
		nowUTC:       nowUTC,
	}
}

// GetDailySchedule retorna as viagens da garagem cuja partida local na origem ocorre na data informada.
func (s *ScheduleService) GetDailySchedule(ctx context.Context, garageCode, dateStr string) (DailyScheduleResponse, error) {
	if err := domain.ValidateASCIIField("garage_code", garageCode, 6); err != nil {
		return DailyScheduleResponse{}, domain.NewAppError(domain.ErrValidation, "invalid_garage_code", err.Error(), nil)
	}
	if _, err := domain.ParseDateStrict(dateStr); err != nil {
		return DailyScheduleResponse{}, domain.NewAppError(domain.ErrValidation, "invalid_date", "parâmetro date deve estar no formato AAAA-MM-DD", nil)
	}

	trips, err := s.readSchedule(ctx, garageCode, dateStr)
	if err != nil {
		return DailyScheduleResponse{}, err
	}

	items := make([]DailyScheduleTripDTO, 0, len(trips))
	for _, t := range trips {
		origLoc, err := time.LoadLocation(t.OriginTimezone)
		if err != nil {
			return DailyScheduleResponse{}, fmt.Errorf("load origin timezone %s: %w", t.OriginTimezone, err)
		}
		destLoc, err := time.LoadLocation(t.DestinationTimezone)
		if err != nil {
			return DailyScheduleResponse{}, fmt.Errorf("load destination timezone %s: %w", t.DestinationTimezone, err)
		}

		items = append(items, DailyScheduleTripDTO{
			TripID:              t.ID,
			ExternalID:          t.ExternalID,
			LineCode:            t.LineCode,
			Origin:              t.OriginCode,
			OriginTimezone:      t.OriginTimezone,
			Destination:         t.DestinationCode,
			DestinationTimezone: t.DestinationTimezone,
			Departure:           t.DepartureAt.In(origLoc).Format(domain.LocalDateTimeLayout),
			Arrival:             t.ArrivalAt.In(destLoc).Format(domain.LocalDateTimeLayout),
			Status:              t.Status,
			DriverRegistration:  t.DriverRegistration,
			VehiclePrefix:       t.VehiclePrefix,
		})
	}

	return DailyScheduleResponse{
		GarageCode: garageCode,
		Date:       dateStr,
		Trips:      items,
	}, nil
}
