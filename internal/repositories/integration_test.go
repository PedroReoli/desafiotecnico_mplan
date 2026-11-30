package repositories_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/mplan/escala-viagens/internal/database"
	"github.com/mplan/escala-viagens/internal/domain"
	"github.com/mplan/escala-viagens/internal/repositories"
	"github.com/mplan/escala-viagens/internal/services"
)

func TestPostgresIntegration_SyncConcurrentAllocationAndSchedule(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL não definido; pulando teste de integração PostgreSQL")
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, dsn, 5*time.Second, 15*time.Second)
	if err != nil {
		t.Fatalf("falha ao conectar no banco de teste: %v", err)
	}
	defer pool.Close()

	if err := database.ApplyMigrations(ctx, pool, "../../migrations"); err != nil {
		t.Fatalf("falha ao aplicar migrations: %v", err)
	}
	if err := database.ApplySeeds(ctx, pool, "../../seeds"); err != nil {
		t.Fatalf("falha ao aplicar seeds: %v", err)
	}

	if _, err := pool.Exec(ctx, "TRUNCATE TABLE trips RESTART IDENTITY"); err != nil {
		t.Fatalf("falha ao limpar tabela trips: %v", err)
	}

	repo := repositories.NewTripRepository(pool)
	syncSvc := services.NewSyncService(repo, 8*time.Hour)
	allocSvc := services.NewAllocationService(repo, 8*time.Hour)
	schedSvc := services.NewScheduleService(repo)

	syncResp := syncSvc.SyncTrips(ctx, []services.SyncTripInput{
		{
			ExternalID:  "V20261201001",
			GarageCode:  "GAR01",
			LineCode:    "L1020",
			Origin:      "CBA",
			Destination: "GYN",
			Departure:   "2026-12-01T20:00:00",
			Arrival:     "2026-12-02T11:00:00",
			Status:      "scheduled",
			UpdatedAt:   "2026-11-30T14:05:00Z",
		},
		{
			ExternalID:  "V20261201002",
			GarageCode:  "GAR01",
			LineCode:    "L1021",
			Origin:      "BSB",
			Destination: "GYN",
			Departure:   "2026-12-01T22:00:00",
			Arrival:     "2026-12-02T01:00:00",
			Status:      "scheduled",
			UpdatedAt:   "2026-11-30T14:05:00Z",
		},
	})
	if syncResp.Summary.Created != 2 {
		t.Fatalf("esperava 2 viagens criadas, obtido %+v", syncResp.Summary)
	}

	// Concorrência real em duas transações PostgreSQL distintas tentando o mesmo motorista/veículo
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, res := range syncResp.Results {
		wg.Add(1)
		go func(tripID int64) {
			defer wg.Done()
			_, err := allocSvc.AllocateTrip(ctx, tripID, services.AllocateInput{
				DriverRegistration: "12345",
				VehiclePrefix:      "40512",
			})
			errs <- err
		}(*res.TripID)
	}
	wg.Wait()
	close(errs)

	successes, conflicts := 0, 0
	for err := range errs {
		if err == nil {
			successes++
		} else if errors.Is(err, domain.ErrScheduleConflict) {
			conflicts++
		} else {
			t.Fatalf("erro inesperado: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("esperava 1 sucesso e 1 conflito no PostgreSQL, obtido successes=%d conflicts=%d", successes, conflicts)
	}

	schedResp, err := schedSvc.GetDailySchedule(ctx, "GAR01", "2026-12-01")
	if err != nil {
		t.Fatalf("erro ao consultar escala diária: %v", err)
	}
	if len(schedResp.Trips) != 2 {
		t.Fatalf("esperava 2 viagens na escala local de 2026-12-01, obtido %d", len(schedResp.Trips))
	}
}
