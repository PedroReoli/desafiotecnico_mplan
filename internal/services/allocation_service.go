package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
	"github.com/mplan/escala-viagens/internal/repositories"
)

// AllocateInput representa a requisição de alocação de motorista e veículo.
type AllocateInput struct {
	DriverRegistration string `json:"driver_registration"`
	VehiclePrefix      string `json:"vehicle_prefix"`
}

// AllocateResponse representa a resposta de alocação bem-sucedida.
type AllocateResponse struct {
	TripID             int64  `json:"trip_id"`
	DriverRegistration string `json:"driver_registration"`
	VehiclePrefix      string `json:"vehicle_prefix"`
	Status             string `json:"status"`
}

// CancelResponse representa a resposta de cancelamento de viagem.
type CancelResponse struct {
	TripID int64  `json:"trip_id"`
	Status string `json:"status"`
}

// AllocationTx define as operações transacionais para alocação e cancelamento.
type AllocationTx interface {
	GetTripByID(ctx context.Context, id int64) (*domain.Trip, error)
	GetDriver(ctx context.Context, registration string) (*domain.Driver, error)
	GetVehicle(ctx context.Context, prefix string) (*domain.Vehicle, error)
	ListActiveDriverTripsExcluding(ctx context.Context, driverReg string, excludeTripID int64) ([]domain.Trip, error)
	ListActiveVehicleTripsExcluding(ctx context.Context, vehiclePrefix string, excludeTripID int64) ([]domain.Trip, error)
	SetTripAllocation(ctx context.Context, tripID int64, driverReg, vehiclePrefix string) error
	CancelTrip(ctx context.Context, tripID int64) error
}

// AllocationTxRunner executa uma função sob transação serializada.
type AllocationTxRunner func(ctx context.Context, fn func(tx AllocationTx) error) error

// AllocationService coordena alocação, substituição e cancelamento de viagens.
type AllocationService struct {
	runTx         AllocationTxRunner
	minDriverRest time.Duration
}

// NewAllocationService cria o serviço de alocação conectado ao TripRepository.
func NewAllocationService(repo *repositories.TripRepository, minDriverRest time.Duration) *AllocationService {
	return NewAllocationServiceWithRunner(func(ctx context.Context, fn func(tx AllocationTx) error) error {
		return repo.WithMutationTx(ctx, func(m *repositories.MutationTx) error {
			return fn(m)
		})
	}, minDriverRest)
}

// NewAllocationServiceWithRunner permite injetar executor transacional em testes unitários.
func NewAllocationServiceWithRunner(runTx AllocationTxRunner, minDriverRest time.Duration) *AllocationService {
	return &AllocationService{
		runTx:         runTx,
		minDriverRest: minDriverRest,
	}
}

// AllocateTrip aloca ou substitui motorista e veículo em uma viagem de forma atômica.
func (s *AllocationService) AllocateTrip(ctx context.Context, tripID int64, input AllocateInput) (AllocateResponse, error) {
	if err := domain.ValidateDriverRegistration(input.DriverRegistration); err != nil {
		return AllocateResponse{}, domain.NewAppError(domain.ErrValidation, "invalid_driver_registration", err.Error(), nil)
	}
	if err := domain.ValidateASCIIField("vehicle_prefix", input.VehiclePrefix, 6); err != nil {
		return AllocateResponse{}, domain.NewAppError(domain.ErrValidation, "invalid_vehicle_prefix", err.Error(), nil)
	}

	err := s.runTx(ctx, func(tx AllocationTx) error {
		trip, err := tx.GetTripByID(ctx, tripID)
		if err != nil {
			return err
		}
		if trip == nil {
			return domain.NewAppError(domain.ErrNotFound, "trip_not_found", fmt.Sprintf("viagem %d não encontrada", tripID), nil)
		}
		if trip.Status == domain.TripStatusCancelled {
			return domain.NewAppError(domain.ErrTripCancelled, "trip_cancelled", "viagem cancelada não pode receber alocação", nil)
		}

		driver, err := tx.GetDriver(ctx, input.DriverRegistration)
		if err != nil {
			return err
		}
		if driver == nil {
			return domain.NewAppError(domain.ErrNotFound, "driver_not_found", fmt.Sprintf("motorista %s não encontrado", input.DriverRegistration), nil)
		}
		if driver.GarageCode != trip.GarageCode {
			return domain.NewAppError(domain.ErrGarageMismatch, "garage_mismatch", "motorista não pertence à garagem da viagem", nil)
		}

		vehicle, err := tx.GetVehicle(ctx, input.VehiclePrefix)
		if err != nil {
			return err
		}
		if vehicle == nil {
			return domain.NewAppError(domain.ErrNotFound, "vehicle_not_found", fmt.Sprintf("veículo %s não encontrado", input.VehiclePrefix), nil)
		}
		if vehicle.GarageCode != trip.GarageCode {
			return domain.NewAppError(domain.ErrGarageMismatch, "garage_mismatch", "veículo não pertence à garagem da viagem", nil)
		}

		if trip.DriverRegistration != nil && *trip.DriverRegistration == input.DriverRegistration &&
			trip.VehiclePrefix != nil && *trip.VehiclePrefix == input.VehiclePrefix {
			return nil
		}

		vehicleTrips, err := tx.ListActiveVehicleTripsExcluding(ctx, input.VehiclePrefix, trip.ID)
		if err != nil {
			return err
		}
		for _, other := range vehicleTrips {
			if domain.IntervalsOverlap(trip.DepartureAt, trip.ArrivalAt, other.DepartureAt, other.ArrivalAt) {
				return domain.NewAppError(
					domain.ErrScheduleConflict,
					"vehicle_conflict",
					fmt.Sprintf("veículo %s já alocado na viagem conflitante %s", input.VehiclePrefix, other.ExternalID),
					nil,
				)
			}
		}

		driverTrips, err := tx.ListActiveDriverTripsExcluding(ctx, input.DriverRegistration, trip.ID)
		if err != nil {
			return err
		}
		for _, other := range driverTrips {
			if domain.IntervalsOverlap(trip.DepartureAt, trip.ArrivalAt, other.DepartureAt, other.ArrivalAt) {
				return domain.NewAppError(
					domain.ErrScheduleConflict,
					"driver_conflict",
					fmt.Sprintf("motorista %s já alocado na viagem conflitante %s", input.DriverRegistration, other.ExternalID),
					nil,
				)
			}
			if !domain.DriverRestSatisfied(trip.DepartureAt, trip.ArrivalAt, other.DepartureAt, other.ArrivalAt, s.minDriverRest) {
				return domain.NewAppError(
					domain.ErrInsufficientRest,
					"insufficient_rest",
					fmt.Sprintf("motorista %s não cumpre descanso mínimo em relação à viagem %s", input.DriverRegistration, other.ExternalID),
					nil,
				)
			}
		}

		return tx.SetTripAllocation(ctx, trip.ID, input.DriverRegistration, input.VehiclePrefix)
	})
	if err != nil {
		return AllocateResponse{}, err
	}

	return AllocateResponse{
		TripID:             tripID,
		DriverRegistration: input.DriverRegistration,
		VehiclePrefix:      input.VehiclePrefix,
		Status:             "allocated",
	}, nil
}

// CancelTrip cancela uma viagem de forma idempotente, liberando motorista e veículo.
func (s *AllocationService) CancelTrip(ctx context.Context, tripID int64) (CancelResponse, error) {
	err := s.runTx(ctx, func(tx AllocationTx) error {
		trip, err := tx.GetTripByID(ctx, tripID)
		if err != nil {
			return err
		}
		if trip == nil {
			return domain.NewAppError(domain.ErrNotFound, "trip_not_found", fmt.Sprintf("viagem %d não encontrada", tripID), nil)
		}
		if trip.Status == domain.TripStatusCancelled {
			return nil
		}
		return tx.CancelTrip(ctx, trip.ID)
	})
	if err != nil {
		return CancelResponse{}, err
	}

	return CancelResponse{
		TripID: tripID,
		Status: "cancelled",
	}, nil
}
