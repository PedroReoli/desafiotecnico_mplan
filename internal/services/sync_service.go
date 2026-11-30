package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
	"github.com/mplan/escala-viagens/internal/repositories"
)

// SyncTripInput representa um item de viagem recebido em POST /sync/trips.
type SyncTripInput struct {
	ExternalID string `json:"external_id"`
	GarageCode string `json:"garage_code"`
	LineCode   string `json:"line_code"`
	Origin     string `json:"origin"`
	Destination string `json:"destination"`
	Departure  string `json:"departure"`
	Arrival    string `json:"arrival"`
	Status     string `json:"status"`
	UpdatedAt  string `json:"updated_at"`
}

// SyncItemError descreve uma falha isolada em um item do lote.
type SyncItemError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SyncItemResult descreve o resultado individual de um item sincronizado.
type SyncItemResult struct {
	Index      int            `json:"index"`
	ExternalID string         `json:"external_id,omitempty"`
	Outcome    string         `json:"outcome"`
	TripID     *int64         `json:"trip_id,omitempty"`
	Error      *SyncItemError `json:"error,omitempty"`
}

// SyncSummary consolida os contadores do lote processado.
type SyncSummary struct {
	Created      int `json:"created"`
	Updated      int `json:"updated"`
	Unchanged    int `json:"unchanged"`
	IgnoredStale int `json:"ignored_stale"`
	Failed       int `json:"failed"`
}

// SyncResponse é o contrato de resposta de POST /sync/trips.
type SyncResponse struct {
	Results []SyncItemResult `json:"results"`
	Summary SyncSummary      `json:"summary"`
}

// SyncTx define as operações transacionais necessárias para sincronização.
type SyncTx interface {
	GarageExists(ctx context.Context, code string) (bool, error)
	GetTerminal(ctx context.Context, code string) (domain.Terminal, error)
	GetTripByExternalID(ctx context.Context, externalID string) (*domain.Trip, error)
	InsertTrip(ctx context.Context, trip domain.Trip) (int64, error)
	UpdateTripFromSync(ctx context.Context, trip domain.Trip) error
	DriverBelongsToGarage(ctx context.Context, registration, garageCode string) (bool, error)
	VehicleBelongsToGarage(ctx context.Context, prefix, garageCode string) (bool, error)
	ListActiveDriverTripsExcluding(ctx context.Context, driverReg string, excludeTripID int64) ([]domain.Trip, error)
	ListActiveVehicleTripsExcluding(ctx context.Context, vehiclePrefix string, excludeTripID int64) ([]domain.Trip, error)
}

// SyncTxRunner executa uma função sob transação serializada.
type SyncTxRunner func(ctx context.Context, fn func(tx SyncTx) error) error

// SyncService coordena a sincronização idempotente de viagens.
type SyncService struct {
	runTx         SyncTxRunner
	minDriverRest time.Duration
}

// NewSyncService cria o serviço de sincronização conectado ao TripRepository.
func NewSyncService(repo *repositories.TripRepository, minDriverRest time.Duration) *SyncService {
	return NewSyncServiceWithRunner(func(ctx context.Context, fn func(tx SyncTx) error) error {
		return repo.WithMutationTx(ctx, func(m *repositories.MutationTx) error {
			return fn(m)
		})
	}, minDriverRest)
}

// NewSyncServiceWithRunner permite injetar executor transacional em testes unitários.
func NewSyncServiceWithRunner(runTx SyncTxRunner, minDriverRest time.Duration) *SyncService {
	return &SyncService{
		runTx:         runTx,
		minDriverRest: minDriverRest,
	}
}

// SyncTrips processa cada item do lote em sua própria transação isolada, na ordem de entrada.
func (s *SyncService) SyncTrips(ctx context.Context, items []SyncTripInput) SyncResponse {
	resp := SyncResponse{
		Results: make([]SyncItemResult, 0, len(items)),
	}

	for idx, item := range items {
		res := s.syncSingleItem(ctx, idx, item)
		resp.Results = append(resp.Results, res)
		switch res.Outcome {
		case "created":
			resp.Summary.Created++
		case "updated":
			resp.Summary.Updated++
		case "unchanged":
			resp.Summary.Unchanged++
		case "ignored_stale":
			resp.Summary.IgnoredStale++
		case "failed":
			resp.Summary.Failed++
		}
	}

	return resp
}

func (s *SyncService) syncSingleItem(ctx context.Context, idx int, item SyncTripInput) SyncItemResult {
	if err := validateSyncInputFields(item); err != nil {
		return failedResult(idx, item.ExternalID, "validation_error", err.Error())
	}

	updatedAtUTC, err := domain.ParseRFC3339Strict(item.UpdatedAt)
	if err != nil {
		return failedResult(idx, item.ExternalID, "invalid_timestamp", "updated_at deve estar em RFC3339 com offset explícito")
	}

	status := domain.TripStatus(item.Status)
	var result SyncItemResult

	txErr := s.runTx(ctx, func(tx SyncTx) error {
		garageOK, err := tx.GarageExists(ctx, item.GarageCode)
		if err != nil {
			return err
		}
		if !garageOK {
			result = failedResult(idx, item.ExternalID, "garage_not_found", fmt.Sprintf("garagem %s não encontrada", item.GarageCode))
			return errItemRejected
		}

		originTerm, err := tx.GetTerminal(ctx, item.Origin)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				result = failedResult(idx, item.ExternalID, "terminal_not_found", fmt.Sprintf("terminal de origem %s não encontrado", item.Origin))
				return errItemRejected
			}
			return err
		}

		destTerm, err := tx.GetTerminal(ctx, item.Destination)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				result = failedResult(idx, item.ExternalID, "terminal_not_found", fmt.Sprintf("terminal de destino %s não encontrado", item.Destination))
				return errItemRejected
			}
			return err
		}

		departureUTC, err := domain.ParseLocalDateTimeStrict(item.Departure, originTerm.Timezone)
		if err != nil {
			result = failedResult(idx, item.ExternalID, "invalid_departure", err.Error())
			return errItemRejected
		}

		arrivalUTC, err := domain.ParseLocalDateTimeStrict(item.Arrival, destTerm.Timezone)
		if err != nil {
			result = failedResult(idx, item.ExternalID, "invalid_arrival", err.Error())
			return errItemRejected
		}

		if !arrivalUTC.After(departureUTC) {
			result = failedResult(idx, item.ExternalID, "invalid_interval", "chegada em UTC deve ser estritamente posterior à partida em UTC")
			return errItemRejected
		}

		payloadHash := domain.ComputeSyncPayloadHash(
			item.ExternalID, item.GarageCode, item.LineCode, item.Origin, item.Destination,
			departureUTC, arrivalUTC, status, updatedAtUTC,
		)

		existing, err := tx.GetTripByExternalID(ctx, item.ExternalID)
		if err != nil {
			return err
		}

		if existing == nil {
			newTrip := domain.Trip{
				ExternalID:        item.ExternalID,
				GarageCode:        item.GarageCode,
				LineCode:          item.LineCode,
				OriginCode:        item.Origin,
				DestinationCode:   item.Destination,
				DepartureAt:       departureUTC,
				ArrivalAt:         arrivalUTC,
				Status:            status,
				SourceUpdatedAt:   updatedAtUTC,
				SourcePayloadHash: payloadHash,
			}
			id, err := tx.InsertTrip(ctx, newTrip)
			if err != nil {
				return err
			}
			result = SyncItemResult{
				Index:      idx,
				ExternalID: item.ExternalID,
				Outcome:    "created",
				TripID:     &id,
			}
			return nil
		}

		if updatedAtUTC.Before(existing.SourceUpdatedAt) {
			id := existing.ID
			result = SyncItemResult{
				Index:      idx,
				ExternalID: item.ExternalID,
				Outcome:    "ignored_stale",
				TripID:     &id,
			}
			return nil
		}

		if updatedAtUTC.Equal(existing.SourceUpdatedAt) {
			if payloadHash == existing.SourcePayloadHash {
				id := existing.ID
				result = SyncItemResult{
					Index:      idx,
					ExternalID: item.ExternalID,
					Outcome:    "unchanged",
					TripID:     &id,
				}
				return nil
			}
			result = failedResult(idx, item.ExternalID, "version_conflict", "mesmo updated_at com conteúdo divergente")
			return errItemRejected
		}

		// Versão estritamente mais nova
		updatedTrip := domain.Trip{
			ID:                 existing.ID,
			ExternalID:         item.ExternalID,
			GarageCode:         item.GarageCode,
			LineCode:           item.LineCode,
			OriginCode:         item.Origin,
			DestinationCode:    item.Destination,
			DepartureAt:        departureUTC,
			ArrivalAt:          arrivalUTC,
			Status:             status,
			SourceUpdatedAt:    updatedAtUTC,
			SourcePayloadHash:  payloadHash,
			DriverRegistration: existing.DriverRegistration,
			VehiclePrefix:      existing.VehiclePrefix,
		}

		if status == domain.TripStatusCancelled {
			updatedTrip.DriverRegistration = nil
			updatedTrip.VehiclePrefix = nil
		} else if existing.DriverRegistration != nil && existing.VehiclePrefix != nil {
			scheduleChanged := !departureUTC.Equal(existing.DepartureAt) ||
				!arrivalUTC.Equal(existing.ArrivalAt) ||
				item.GarageCode != existing.GarageCode

			if scheduleChanged {
				if err := s.revalidateExistingAllocation(ctx, tx, updatedTrip); err != nil {
					result = failedResult(idx, item.ExternalID, "allocation_conflict", err.Error())
					return errItemRejected
				}
			}
		}

		if err := tx.UpdateTripFromSync(ctx, updatedTrip); err != nil {
			return err
		}

		id := existing.ID
		result = SyncItemResult{
			Index:      idx,
			ExternalID: item.ExternalID,
			Outcome:    "updated",
			TripID:     &id,
		}
		return nil
	})

	if txErr != nil {
		if errors.Is(txErr, errItemRejected) {
			return result
		}
		return failedResult(idx, item.ExternalID, "internal_error", "falha ao persistir item da sincronização")
	}

	return result
}

func (s *SyncService) revalidateExistingAllocation(ctx context.Context, tx SyncTx, trip domain.Trip) error {
	driverReg := *trip.DriverRegistration
	vehiclePrefix := *trip.VehiclePrefix

	driverOK, err := tx.DriverBelongsToGarage(ctx, driverReg, trip.GarageCode)
	if err != nil {
		return err
	}
	if !driverOK {
		return fmt.Errorf("motorista %s não pertence à garagem %s", driverReg, trip.GarageCode)
	}

	vehicleOK, err := tx.VehicleBelongsToGarage(ctx, vehiclePrefix, trip.GarageCode)
	if err != nil {
		return err
	}
	if !vehicleOK {
		return fmt.Errorf("veículo %s não pertence à garagem %s", vehiclePrefix, trip.GarageCode)
	}

	vehicleTrips, err := tx.ListActiveVehicleTripsExcluding(ctx, vehiclePrefix, trip.ID)
	if err != nil {
		return err
	}
	for _, other := range vehicleTrips {
		if domain.IntervalsOverlap(trip.DepartureAt, trip.ArrivalAt, other.DepartureAt, other.ArrivalAt) {
			return fmt.Errorf("veículo %s possui conflito com viagem %s", vehiclePrefix, other.ExternalID)
		}
	}

	driverTrips, err := tx.ListActiveDriverTripsExcluding(ctx, driverReg, trip.ID)
	if err != nil {
		return err
	}
	for _, other := range driverTrips {
		if !domain.DriverRestSatisfied(trip.DepartureAt, trip.ArrivalAt, other.DepartureAt, other.ArrivalAt, s.minDriverRest) {
			return fmt.Errorf("motorista %s viola conflito ou descanso mínimo com viagem %s", driverReg, other.ExternalID)
		}
	}

	return nil
}

var errItemRejected = errors.New("sync item rejected")

func validateSyncInputFields(item SyncTripInput) error {
	if err := domain.ValidateASCIIField("external_id", item.ExternalID, 12); err != nil {
		return err
	}
	if err := domain.ValidateASCIIField("garage_code", item.GarageCode, 6); err != nil {
		return err
	}
	if err := domain.ValidateASCIIField("line_code", item.LineCode, 6); err != nil {
		return err
	}
	if err := domain.ValidateTerminalCode("origin", item.Origin); err != nil {
		return err
	}
	if err := domain.ValidateTerminalCode("destination", item.Destination); err != nil {
		return err
	}
	if item.Status != string(domain.TripStatusScheduled) && item.Status != string(domain.TripStatusCancelled) {
		return fmt.Errorf("status deve ser 'scheduled' ou 'cancelled'")
	}
	if item.Departure == "" {
		return fmt.Errorf("departure é obrigatório")
	}
	if item.Arrival == "" {
		return fmt.Errorf("arrival é obrigatório")
	}
	return nil
}

func failedResult(idx int, externalID, code, msg string) SyncItemResult {
	return SyncItemResult{
		Index:      idx,
		ExternalID: externalID,
		Outcome:    "failed",
		Error: &SyncItemError{
			Code:    code,
			Message: msg,
		},
	}
}
