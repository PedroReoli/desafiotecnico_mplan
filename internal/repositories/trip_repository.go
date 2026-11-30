package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mplan/escala-viagens/internal/database"
	"github.com/mplan/escala-viagens/internal/domain"
)

// TripRepository encapsula o acesso PostgreSQL para viagens e cadastros de apoio.
type TripRepository struct {
	pool *pgxpool.Pool
}

// NewTripRepository cria uma instância do repositório de viagens.
func NewTripRepository(pool *pgxpool.Pool) *TripRepository {
	return &TripRepository{pool: pool}
}

// WithMutationTx executa fn dentro de uma transação serializada pelo lock consultivo global.
func (r *TripRepository) WithMutationTx(ctx context.Context, fn func(tx *MutationTx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := database.AcquireMutationLock(ctx, tx); err != nil {
		return fmt.Errorf("acquire mutation lock: %w", err)
	}

	if err := fn(&MutationTx{tx: tx}); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// MutationTx expõe operações transacionais executadas sob o lock consultivo global.
type MutationTx struct {
	tx pgx.Tx
}

func (m *MutationTx) GarageExists(ctx context.Context, code string) (bool, error) {
	var exists bool
	err := m.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM garages WHERE code = $1)", code).Scan(&exists)
	return exists, err
}

func (m *MutationTx) GetTerminal(ctx context.Context, code string) (domain.Terminal, error) {
	var t domain.Terminal
	err := m.tx.QueryRow(ctx, "SELECT code, city, timezone FROM terminals WHERE code = $1", code).
		Scan(&t.Code, &t.City, &t.Timezone)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Terminal{}, domain.ErrNotFound
	}
	return t, err
}

func (m *MutationTx) GetTripByExternalID(ctx context.Context, externalID string) (*domain.Trip, error) {
	const q = `
		SELECT id, external_id, garage_code, line_code, origin_code, destination_code,
		       departure_at, arrival_at, status, source_updated_at, source_payload_hash,
		       driver_registration, vehicle_prefix, created_at, updated_at
		FROM trips
		WHERE external_id = $1
	`
	var t domain.Trip
	err := m.tx.QueryRow(ctx, q, externalID).Scan(
		&t.ID, &t.ExternalID, &t.GarageCode, &t.LineCode, &t.OriginCode, &t.DestinationCode,
		&t.DepartureAt, &t.ArrivalAt, &t.Status, &t.SourceUpdatedAt, &t.SourcePayloadHash,
		&t.DriverRegistration, &t.VehiclePrefix, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (m *MutationTx) InsertTrip(ctx context.Context, trip domain.Trip) (int64, error) {
	const q = `
		INSERT INTO trips (
			external_id, garage_code, line_code, origin_code, destination_code,
			departure_at, arrival_at, status, source_updated_at, source_payload_hash,
			driver_registration, vehicle_prefix
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULL, NULL)
		RETURNING id
	`
	var id int64
	err := m.tx.QueryRow(ctx, q,
		trip.ExternalID, trip.GarageCode, trip.LineCode, trip.OriginCode, trip.DestinationCode,
		trip.DepartureAt, trip.ArrivalAt, string(trip.Status), trip.SourceUpdatedAt, trip.SourcePayloadHash,
	).Scan(&id)
	return id, err
}

func (m *MutationTx) UpdateTripFromSync(ctx context.Context, trip domain.Trip) error {
	const q = `
		UPDATE trips
		SET garage_code = $2,
		    line_code = $3,
		    origin_code = $4,
		    destination_code = $5,
		    departure_at = $6,
		    arrival_at = $7,
		    status = $8,
		    source_updated_at = $9,
		    source_payload_hash = $10,
		    driver_registration = $11,
		    vehicle_prefix = $12,
		    updated_at = NOW()
		WHERE id = $1
	`
	_, err := m.tx.Exec(ctx, q,
		trip.ID, trip.GarageCode, trip.LineCode, trip.OriginCode, trip.DestinationCode,
		trip.DepartureAt, trip.ArrivalAt, string(trip.Status), trip.SourceUpdatedAt, trip.SourcePayloadHash,
		trip.DriverRegistration, trip.VehiclePrefix,
	)
	return err
}

func (m *MutationTx) GetTripByID(ctx context.Context, id int64) (*domain.Trip, error) {
	const q = `
		SELECT id, external_id, garage_code, line_code, origin_code, destination_code,
		       departure_at, arrival_at, status, source_updated_at, source_payload_hash,
		       driver_registration, vehicle_prefix, created_at, updated_at
		FROM trips
		WHERE id = $1
	`
	var t domain.Trip
	err := m.tx.QueryRow(ctx, q, id).Scan(
		&t.ID, &t.ExternalID, &t.GarageCode, &t.LineCode, &t.OriginCode, &t.DestinationCode,
		&t.DepartureAt, &t.ArrivalAt, &t.Status, &t.SourceUpdatedAt, &t.SourcePayloadHash,
		&t.DriverRegistration, &t.VehiclePrefix, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (m *MutationTx) GetDriver(ctx context.Context, registration string) (*domain.Driver, error) {
	var d domain.Driver
	err := m.tx.QueryRow(ctx, "SELECT registration, name, garage_code FROM drivers WHERE registration = $1", registration).
		Scan(&d.Registration, &d.Name, &d.GarageCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (m *MutationTx) GetVehicle(ctx context.Context, prefix string) (*domain.Vehicle, error) {
	var v domain.Vehicle
	err := m.tx.QueryRow(ctx, "SELECT prefix, garage_code FROM vehicles WHERE prefix = $1", prefix).
		Scan(&v.Prefix, &v.GarageCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (m *MutationTx) SetTripAllocation(ctx context.Context, tripID int64, driverReg, vehiclePrefix string) error {
	_, err := m.tx.Exec(ctx, `
		UPDATE trips
		SET driver_registration = $2,
		    vehicle_prefix = $3,
		    updated_at = NOW()
		WHERE id = $1
	`, tripID, driverReg, vehiclePrefix)
	return err
}

func (m *MutationTx) CancelTrip(ctx context.Context, tripID int64) error {
	_, err := m.tx.Exec(ctx, `
		UPDATE trips
		SET status = 'cancelled',
		    driver_registration = NULL,
		    vehicle_prefix = NULL,
		    updated_at = NOW()
		WHERE id = $1
	`, tripID)
	return err
}

func (m *MutationTx) DriverBelongsToGarage(ctx context.Context, registration, garageCode string) (bool, error) {
	var ok bool
	err := m.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM drivers WHERE registration = $1 AND garage_code = $2)", registration, garageCode).Scan(&ok)
	return ok, err
}

func (m *MutationTx) VehicleBelongsToGarage(ctx context.Context, prefix, garageCode string) (bool, error) {
	var ok bool
	err := m.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM vehicles WHERE prefix = $1 AND garage_code = $2)", prefix, garageCode).Scan(&ok)
	return ok, err
}

func (m *MutationTx) ListActiveDriverTripsExcluding(ctx context.Context, driverReg string, excludeTripID int64) ([]domain.Trip, error) {
	const q = `
		SELECT id, external_id, departure_at, arrival_at
		FROM trips
		WHERE driver_registration = $1
		  AND status = 'scheduled'
		  AND id <> $2
	`
	return m.queryTripIntervals(ctx, q, driverReg, excludeTripID)
}

func (m *MutationTx) ListActiveVehicleTripsExcluding(ctx context.Context, vehiclePrefix string, excludeTripID int64) ([]domain.Trip, error) {
	const q = `
		SELECT id, external_id, departure_at, arrival_at
		FROM trips
		WHERE vehicle_prefix = $1
		  AND status = 'scheduled'
		  AND id <> $2
	`
	return m.queryTripIntervals(ctx, q, vehiclePrefix, excludeTripID)
}

func (m *MutationTx) queryTripIntervals(ctx context.Context, query, resourceKey string, excludeTripID int64) ([]domain.Trip, error) {
	rows, err := m.tx.Query(ctx, query, resourceKey, excludeTripID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trips []domain.Trip
	for rows.Next() {
		var t domain.Trip
		if err := rows.Scan(&t.ID, &t.ExternalID, &t.DepartureAt, &t.ArrivalAt); err != nil {
			return nil, err
		}
		trips = append(trips, t)
	}
	return trips, rows.Err()
}

// ListDailyScheduleTrips retorna as viagens da garagem cuja data local da partida no terminal de origem
// corresponde a dateStr (AAAA-MM-DD), executando em snapshot REPEATABLE READ READ ONLY.
func (r *TripRepository) ListDailyScheduleTrips(ctx context.Context, garageCode, dateStr string) ([]domain.ScheduleTrip, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return nil, fmt.Errorf("begin read tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var exists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM garages WHERE code = $1)", garageCode).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.NewAppError(domain.ErrNotFound, "garage_not_found", fmt.Sprintf("garagem %s não encontrada", garageCode), nil)
	}

	const q = `
		SELECT t.id, t.external_id, t.garage_code, t.line_code, t.origin_code, t.destination_code,
		       t.departure_at, t.arrival_at, t.status, t.source_updated_at, t.source_payload_hash,
		       t.driver_registration, t.vehicle_prefix, t.created_at, t.updated_at,
		       orig.timezone, dest.timezone
		FROM trips t
		JOIN terminals orig ON orig.code = t.origin_code
		JOIN terminals dest ON dest.code = t.destination_code
		WHERE t.garage_code = $1
		  AND (t.departure_at AT TIME ZONE orig.timezone)::date = $2::date
		ORDER BY t.departure_at ASC, t.external_id ASC
	`
	rows, err := tx.Query(ctx, q, garageCode, dateStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.ScheduleTrip
	for rows.Next() {
		var st domain.ScheduleTrip
		if err := rows.Scan(
			&st.ID, &st.ExternalID, &st.GarageCode, &st.LineCode, &st.OriginCode, &st.DestinationCode,
			&st.DepartureAt, &st.ArrivalAt, &st.Status, &st.SourceUpdatedAt, &st.SourcePayloadHash,
			&st.DriverRegistration, &st.VehiclePrefix, &st.CreatedAt, &st.UpdatedAt,
			&st.OriginTimezone, &st.DestinationTimezone,
		); err != nil {
			return nil, err
		}
		result = append(result, st)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit read tx: %w", err)
	}
	return result, nil
}
