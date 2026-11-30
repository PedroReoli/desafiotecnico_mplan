package services

import (
	"context"
	"testing"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
)

type fakeSyncStore struct {
	garages   map[string]bool
	terminals map[string]domain.Terminal
	drivers   map[string]string // registration -> garageCode
	vehicles  map[string]string // prefix -> garageCode
	trips     map[string]domain.Trip
	nextID    int64
}

func newFakeSyncStore() *fakeSyncStore {
	return &fakeSyncStore{
		garages: map[string]bool{"GAR01": true},
		terminals: map[string]domain.Terminal{
			"CBA": {Code: "CBA", City: "Cuiabá", Timezone: "America/Cuiaba"},
			"GYN": {Code: "GYN", City: "Goiânia", Timezone: "America/Sao_Paulo"},
			"BSB": {Code: "BSB", City: "Brasília", Timezone: "America/Sao_Paulo"},
		},
		drivers: map[string]string{"12345": "GAR01"},
		vehicles: map[string]string{"40512": "GAR01"},
		trips:   make(map[string]domain.Trip),
		nextID:  1,
	}
}

func (f *fakeSyncStore) runner() SyncTxRunner {
	return func(ctx context.Context, fn func(tx SyncTx) error) error {
		snapshot := make(map[string]domain.Trip, len(f.trips))
		for k, v := range f.trips {
			snapshot[k] = v
		}
		tx := &fakeSyncTx{store: f}
		if err := fn(tx); err != nil {
			f.trips = snapshot
			return err
		}
		return nil
	}
}

type fakeSyncTx struct {
	store *fakeSyncStore
}

func (tx *fakeSyncTx) GarageExists(_ context.Context, code string) (bool, error) {
	return tx.store.garages[code], nil
}

func (tx *fakeSyncTx) GetTerminal(_ context.Context, code string) (domain.Terminal, error) {
	t, ok := tx.store.terminals[code]
	if !ok {
		return domain.Terminal{}, domain.ErrNotFound
	}
	return t, nil
}

func (tx *fakeSyncTx) GetTripByExternalID(_ context.Context, externalID string) (*domain.Trip, error) {
	t, ok := tx.store.trips[externalID]
	if !ok {
		return nil, nil
	}
	cp := t
	return &cp, nil
}

func (tx *fakeSyncTx) InsertTrip(_ context.Context, trip domain.Trip) (int64, error) {
	id := tx.store.nextID
	tx.store.nextID++
	trip.ID = id
	tx.store.trips[trip.ExternalID] = trip
	return id, nil
}

func (tx *fakeSyncTx) UpdateTripFromSync(_ context.Context, trip domain.Trip) error {
	tx.store.trips[trip.ExternalID] = trip
	return nil
}

func (tx *fakeSyncTx) DriverBelongsToGarage(_ context.Context, reg, garage string) (bool, error) {
	return tx.store.drivers[reg] == garage, nil
}

func (tx *fakeSyncTx) VehicleBelongsToGarage(_ context.Context, prefix, garage string) (bool, error) {
	return tx.store.vehicles[prefix] == garage, nil
}

func (tx *fakeSyncTx) ListActiveDriverTripsExcluding(_ context.Context, driverReg string, excludeID int64) ([]domain.Trip, error) {
	var res []domain.Trip
	for _, t := range tx.store.trips {
		if t.ID != excludeID && t.Status == domain.TripStatusScheduled && t.DriverRegistration != nil && *t.DriverRegistration == driverReg {
			res = append(res, t)
		}
	}
	return res, nil
}

func (tx *fakeSyncTx) ListActiveVehicleTripsExcluding(_ context.Context, vehiclePrefix string, excludeID int64) ([]domain.Trip, error) {
	var res []domain.Trip
	for _, t := range tx.store.trips {
		if t.ID != excludeID && t.Status == domain.TripStatusScheduled && t.VehiclePrefix != nil && *t.VehiclePrefix == vehiclePrefix {
			res = append(res, t)
		}
	}
	return res, nil
}

func TestSyncTrips_IdempotencyStaleConflictAndBatchIsolation(t *testing.T) {
	store := newFakeSyncStore()
	svc := NewSyncServiceWithRunner(store.runner(), 8*time.Hour)
	ctx := context.Background()

	base := SyncTripInput{
		ExternalID:  "V20261201001",
		GarageCode:  "GAR01",
		LineCode:    "L1020",
		Origin:      "CBA",
		Destination: "GYN",
		Departure:   "2026-12-01T20:00:00",
		Arrival:     "2026-12-02T11:00:00",
		Status:      "scheduled",
		UpdatedAt:   "2026-11-30T14:05:00Z",
	}

	// S01 + S03: item 0 válido, item 1 inválido, item 2 válido
	bad := base
	bad.ExternalID = "V_BAD"
	bad.Origin = "ZZZ"

	second := base
	second.ExternalID = "V20261201002"

	resp := svc.SyncTrips(ctx, []SyncTripInput{base, bad, second})
	if resp.Summary.Created != 2 || resp.Summary.Failed != 1 {
		t.Fatalf("resumo inesperado: %+v", resp.Summary)
	}
	if resp.Results[1].Error == nil || resp.Results[1].Error.Code != "terminal_not_found" {
		t.Fatalf("erro esperado para item inválido, obtido: %+v", resp.Results[1])
	}

	// S01: reenvio idêntico -> unchanged
	resp = svc.SyncTrips(ctx, []SyncTripInput{base})
	if resp.Summary.Unchanged != 1 {
		t.Fatalf("esperava unchanged=1, obtido %+v", resp.Summary)
	}

	// S02: versão mais antiga -> ignored_stale
	older := base
	older.UpdatedAt = "2026-11-30T14:00:00Z"
	older.LineCode = "L9999"
	resp = svc.SyncTrips(ctx, []SyncTripInput{older})
	if resp.Summary.IgnoredStale != 1 {
		t.Fatalf("esperava ignored_stale=1, obtido %+v", resp.Summary)
	}
	if store.trips[base.ExternalID].LineCode != "L1020" {
		t.Fatalf("versão antiga não deve sobrescrever")
	}

	// S05: mesma versão com payload divergente -> failed (version_conflict)
	divergent := base
	divergent.LineCode = "L2020"
	resp = svc.SyncTrips(ctx, []SyncTripInput{divergent})
	if resp.Summary.Failed != 1 || resp.Results[0].Error.Code != "version_conflict" {
		t.Fatalf("esperava version_conflict, obtido %+v", resp.Results[0])
	}
}

func TestSyncTrips_LocalCancelAndScheduleRevalidation(t *testing.T) {
	store := newFakeSyncStore()
	svc := NewSyncServiceWithRunner(store.runner(), 8*time.Hour)
	ctx := context.Background()

	trip1 := SyncTripInput{
		ExternalID:  "V1",
		GarageCode:  "GAR01",
		LineCode:    "L10",
		Origin:      "BSB",
		Destination: "GYN",
		Departure:   "2026-12-01T08:00:00",
		Arrival:     "2026-12-01T11:00:00",
		Status:      "scheduled",
		UpdatedAt:   "2026-11-30T10:00:00Z",
	}
	trip2 := SyncTripInput{
		ExternalID:  "V2",
		GarageCode:  "GAR01",
		LineCode:    "L20",
		Origin:      "BSB",
		Destination: "GYN",
		Departure:   "2026-12-01T20:00:00",
		Arrival:     "2026-12-01T23:00:00",
		Status:      "scheduled",
		UpdatedAt:   "2026-11-30T10:00:00Z",
	}
	svc.SyncTrips(ctx, []SyncTripInput{trip1, trip2})

	// Simula alocação do mesmo motorista/veículo em V1 e V2 (9h de intervalo entre 11:00 e 20:00 -> válido)
	drv := "12345"
	veh := "40512"
	t1 := store.trips["V1"]
	t1.DriverRegistration = &drv
	t1.VehiclePrefix = &veh
	store.trips["V1"] = t1

	t2 := store.trips["V2"]
	t2.DriverRegistration = &drv
	t2.VehiclePrefix = &veh
	store.trips["V2"] = t2

	// A05: sync mais novo tenta mover chegada de V1 para 14:00 (descanso vira 6h < 8h) -> deve falhar atomicamente
	conflictUpdate := trip1
	conflictUpdate.Arrival = "2026-12-01T14:00:00"
	conflictUpdate.UpdatedAt = "2026-11-30T11:00:00Z"
	resp := svc.SyncTrips(ctx, []SyncTripInput{conflictUpdate})
	if resp.Summary.Failed != 1 || resp.Results[0].Error.Code != "allocation_conflict" {
		t.Fatalf("esperava allocation_conflict, obtido %+v", resp.Results[0])
	}
	if !store.trips["V1"].ArrivalAt.Equal(t1.ArrivalAt) {
		t.Fatalf("horário de V1 não deveria ter sido alterado após rejeição")
	}

	// C02: cancelamento local preserva source_updated_at; reenvio da mesma versão não reativa
	t1.Status = domain.TripStatusCancelled
	t1.DriverRegistration = nil
	t1.VehiclePrefix = nil
	store.trips["V1"] = t1

	resp = svc.SyncTrips(ctx, []SyncTripInput{trip1})
	if resp.Summary.Unchanged != 1 || store.trips["V1"].Status != domain.TripStatusCancelled {
		t.Fatalf("reenvio da mesma versão não deve reativar cancelamento local: %+v", resp.Results[0])
	}

	// C03: versão maior scheduled reativa sem restaurar alocação
	reactivate := trip1
	reactivate.UpdatedAt = "2026-11-30T12:00:00Z"
	resp = svc.SyncTrips(ctx, []SyncTripInput{reactivate})
	if resp.Summary.Updated != 1 || store.trips["V1"].Status != domain.TripStatusScheduled || store.trips["V1"].DriverRegistration != nil {
		t.Fatalf("esperava reativação sem restaurar alocação: %+v", store.trips["V1"])
	}
}
