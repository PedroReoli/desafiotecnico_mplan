package services

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
)

type fakeAllocStore struct {
	mu       sync.Mutex
	drivers  map[string]domain.Driver
	vehicles map[string]domain.Vehicle
	trips    map[int64]domain.Trip
}

func newFakeAllocStore() *fakeAllocStore {
	base := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	return &fakeAllocStore{
		drivers: map[string]domain.Driver{
			"12345": {Registration: "12345", Name: "João", GarageCode: "GAR01"},
			"23456": {Registration: "23456", Name: "Carlos", GarageCode: "GAR01"},
			"99999": {Registration: "99999", Name: "Outro", GarageCode: "GAR02"},
		},
		vehicles: map[string]domain.Vehicle{
			"40512": {Prefix: "40512", GarageCode: "GAR01"},
			"40513": {Prefix: "40513", GarageCode: "GAR01"},
			"50101": {Prefix: "50101", GarageCode: "GAR02"},
		},
		trips: map[int64]domain.Trip{
			1: {
				ID:          1,
				ExternalID:  "V1",
				GarageCode:  "GAR01",
				DepartureAt: base,
				ArrivalAt:   base.Add(4 * time.Hour), // 08:00 - 12:00
				Status:      domain.TripStatusScheduled,
			},
			2: {
				ID:          2,
				ExternalID:  "V2",
				GarageCode:  "GAR01",
				DepartureAt: base.Add(11*time.Hour + 59*time.Minute), // 19:59 (7h59 após V1)
				ArrivalAt:   base.Add(14 * time.Hour),
				Status:      domain.TripStatusScheduled,
			},
			3: {
				ID:          3,
				ExternalID:  "V3",
				GarageCode:  "GAR01",
				DepartureAt: base.Add(12 * time.Hour), // 20:00 (exatas 8h após V1)
				ArrivalAt:   base.Add(15 * time.Hour),
				Status:      domain.TripStatusScheduled,
			},
			4: {
				ID:          4,
				ExternalID:  "V4",
				GarageCode:  "GAR01",
				DepartureAt: base.Add(1 * time.Hour), // 09:00 - 11:00 (sobrepõe V1)
				ArrivalAt:   base.Add(3 * time.Hour),
				Status:      domain.TripStatusScheduled,
			},
		},
	}
}

func (f *fakeAllocStore) runner() AllocationTxRunner {
	return func(ctx context.Context, fn func(tx AllocationTx) error) error {
		f.mu.Lock()
		defer f.mu.Unlock()

		snapshot := make(map[int64]domain.Trip, len(f.trips))
		for k, v := range f.trips {
			snapshot[k] = v
		}
		if err := fn(&fakeAllocTx{store: f}); err != nil {
			f.trips = snapshot
			return err
		}
		return nil
	}
}

type fakeAllocTx struct {
	store *fakeAllocStore
}

func (tx *fakeAllocTx) GetTripByID(_ context.Context, id int64) (*domain.Trip, error) {
	t, ok := tx.store.trips[id]
	if !ok {
		return nil, nil
	}
	cp := t
	return &cp, nil
}

func (tx *fakeAllocTx) GetDriver(_ context.Context, reg string) (*domain.Driver, error) {
	d, ok := tx.store.drivers[reg]
	if !ok {
		return nil, nil
	}
	return &d, nil
}

func (tx *fakeAllocTx) GetVehicle(_ context.Context, prefix string) (*domain.Vehicle, error) {
	v, ok := tx.store.vehicles[prefix]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

func (tx *fakeAllocTx) ListActiveDriverTripsExcluding(_ context.Context, driverReg string, excludeID int64) ([]domain.Trip, error) {
	var res []domain.Trip
	for _, t := range tx.store.trips {
		if t.ID != excludeID && t.Status == domain.TripStatusScheduled && t.DriverRegistration != nil && *t.DriverRegistration == driverReg {
			res = append(res, t)
		}
	}
	return res, nil
}

func (tx *fakeAllocTx) ListActiveVehicleTripsExcluding(_ context.Context, vehiclePrefix string, excludeID int64) ([]domain.Trip, error) {
	var res []domain.Trip
	for _, t := range tx.store.trips {
		if t.ID != excludeID && t.Status == domain.TripStatusScheduled && t.VehiclePrefix != nil && *t.VehiclePrefix == vehiclePrefix {
			res = append(res, t)
		}
	}
	return res, nil
}

func (tx *fakeAllocTx) SetTripAllocation(_ context.Context, tripID int64, driverReg, vehiclePrefix string) error {
	t := tx.store.trips[tripID]
	d := driverReg
	v := vehiclePrefix
	t.DriverRegistration = &d
	t.VehiclePrefix = &v
	tx.store.trips[tripID] = t
	return nil
}

func (tx *fakeAllocTx) CancelTrip(_ context.Context, tripID int64) error {
	t := tx.store.trips[tripID]
	t.Status = domain.TripStatusCancelled
	t.DriverRegistration = nil
	t.VehiclePrefix = nil
	tx.store.trips[tripID] = t
	return nil
}

func TestAllocationService_RestReplacementAndCancel(t *testing.T) {
	store := newFakeAllocStore()
	svc := NewAllocationServiceWithRunner(store.runner(), 8*time.Hour)
	ctx := context.Background()

	// Aloca V1 com motorista 12345 e veículo 40512
	if _, err := svc.AllocateTrip(ctx, 1, AllocateInput{DriverRegistration: "12345", VehiclePrefix: "40512"}); err != nil {
		t.Fatalf("erro inesperado ao alocar V1: %v", err)
	}

	// A03: V2 tem 7h59 de descanso para 12345 -> deve falhar
	_, err := svc.AllocateTrip(ctx, 2, AllocateInput{DriverRegistration: "12345", VehiclePrefix: "40513"})
	if !errors.Is(err, domain.ErrInsufficientRest) {
		t.Fatalf("esperava ErrInsufficientRest, obtido: %v", err)
	}

	// A03: V3 tem exatamente 8h00 de descanso -> deve aceitar
	if _, err := svc.AllocateTrip(ctx, 3, AllocateInput{DriverRegistration: "12345", VehiclePrefix: "40512"}); err != nil {
		t.Fatalf("esperava sucesso com 8h00 de descanso, obtido: %v", err)
	}

	// A04: substituição inválida em V1 (tentar usar motorista 23456 mas veículo 40512 que já está livre em V1;
	// primeiro aloca V4 com 23456/40513, depois tenta substituir V1 para 23456/40513 -> deve falhar e manter 12345/40512 em V1)
	if _, err := svc.AllocateTrip(ctx, 4, AllocateInput{DriverRegistration: "23456", VehiclePrefix: "40513"}); err != nil {
		t.Fatalf("erro inesperado ao alocar V4: %v", err)
	}
	_, err = svc.AllocateTrip(ctx, 1, AllocateInput{DriverRegistration: "23456", VehiclePrefix: "40513"})
	if !errors.Is(err, domain.ErrScheduleConflict) {
		t.Fatalf("esperava ErrScheduleConflict na substituição inválida, obtido: %v", err)
	}
	if *store.trips[1].DriverRegistration != "12345" || *store.trips[1].VehiclePrefix != "40512" {
		t.Fatalf("substituição inválida deveria preservar alocação anterior de V1")
	}

	// Cancelamento libera recursos e impede nova alocação
	if _, err := svc.CancelTrip(ctx, 1); err != nil {
		t.Fatalf("erro ao cancelar V1: %v", err)
	}
	if store.trips[1].DriverRegistration != nil || store.trips[1].VehiclePrefix != nil {
		t.Fatalf("cancelamento deveria liberar motorista e veículo")
	}
	_, err = svc.AllocateTrip(ctx, 1, AllocateInput{DriverRegistration: "12345", VehiclePrefix: "40512"})
	if !errors.Is(err, domain.ErrTripCancelled) {
		t.Fatalf("esperava ErrTripCancelled ao alocar viagem cancelada, obtido: %v", err)
	}
}

func TestAllocationService_ConcurrentSameResource(t *testing.T) {
	store := newFakeAllocStore()
	svc := NewAllocationServiceWithRunner(store.runner(), 8*time.Hour)
	ctx := context.Background()

	var wg sync.WaitGroup
	errs := make(chan error, 2)

	for _, tripID := range []int64{1, 4} {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			_, err := svc.AllocateTrip(ctx, id, AllocateInput{DriverRegistration: "12345", VehiclePrefix: "40512"})
			errs <- err
		}(tripID)
	}
	wg.Wait()
	close(errs)

	successes := 0
	conflicts := 0
	for err := range errs {
		if err == nil {
			successes++
		} else if errors.Is(err, domain.ErrScheduleConflict) {
			conflicts++
		} else {
			t.Fatalf("erro inesperado na concorrência: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("esperava 1 sucesso e 1 conflito, obtido successes=%d conflicts=%d", successes, conflicts)
	}
}
