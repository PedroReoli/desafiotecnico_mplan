-- Migration 0001: Schema inicial da API de Escala de Viagens
-- Tabelas: garages, drivers, vehicles, terminals, trips
-- Restrições: PKs, FKs, UNIQUE(external_id), CHECKs de domínio e alocação

CREATE TABLE IF NOT EXISTS garages (
    code VARCHAR(6) PRIMARY KEY,
    name TEXT NOT NULL,
    CONSTRAINT chk_garages_non_empty CHECK (btrim(code) <> '' AND btrim(name) <> '')
);

CREATE TABLE IF NOT EXISTS drivers (
    registration VARCHAR(8) PRIMARY KEY,
    name TEXT NOT NULL,
    garage_code VARCHAR(6) NOT NULL REFERENCES garages(code),
    CONSTRAINT chk_drivers_registration_format CHECK (registration ~ '^[0-9]{1,8}$'),
    CONSTRAINT chk_drivers_name_non_empty CHECK (btrim(name) <> '')
);

CREATE TABLE IF NOT EXISTS vehicles (
    prefix VARCHAR(6) PRIMARY KEY,
    garage_code VARCHAR(6) NOT NULL REFERENCES garages(code),
    CONSTRAINT chk_vehicles_prefix_length CHECK (char_length(prefix) BETWEEN 1 AND 6 AND btrim(prefix) <> '')
);

CREATE TABLE IF NOT EXISTS terminals (
    code CHAR(3) PRIMARY KEY,
    city TEXT NOT NULL,
    timezone TEXT NOT NULL,
    CONSTRAINT chk_terminals_code_format CHECK (code ~ '^[A-Z]{3}$'),
    CONSTRAINT chk_terminals_non_empty CHECK (btrim(city) <> '' AND btrim(timezone) <> '')
);

CREATE TABLE IF NOT EXISTS trips (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    external_id VARCHAR(12) NOT NULL UNIQUE,
    garage_code VARCHAR(6) NOT NULL REFERENCES garages(code),
    line_code VARCHAR(6) NOT NULL,
    origin_code CHAR(3) NOT NULL REFERENCES terminals(code),
    destination_code CHAR(3) NOT NULL REFERENCES terminals(code),
    departure_at TIMESTAMPTZ NOT NULL,
    arrival_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(10) NOT NULL,
    source_updated_at TIMESTAMPTZ NOT NULL,
    source_payload_hash TEXT NOT NULL,
    driver_registration VARCHAR(8) NULL REFERENCES drivers(registration),
    vehicle_prefix VARCHAR(6) NULL REFERENCES vehicles(prefix),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_trips_non_empty CHECK (btrim(external_id) <> '' AND btrim(line_code) <> '' AND btrim(source_payload_hash) <> ''),
    CONSTRAINT chk_trips_interval CHECK (arrival_at > departure_at),
    CONSTRAINT chk_trips_status CHECK (status IN ('scheduled', 'cancelled')),
    CONSTRAINT chk_trips_allocation_pair CHECK (
        (driver_registration IS NULL AND vehicle_prefix IS NULL)
        OR (driver_registration IS NOT NULL AND vehicle_prefix IS NOT NULL)
    ),
    CONSTRAINT chk_trips_cancelled_no_allocation CHECK (
        status <> 'cancelled' OR (driver_registration IS NULL AND vehicle_prefix IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_trips_garage_departure
    ON trips (garage_code, departure_at, external_id);

CREATE INDEX IF NOT EXISTS idx_trips_driver_departure
    ON trips (driver_registration, departure_at)
    WHERE driver_registration IS NOT NULL AND status = 'scheduled';

CREATE INDEX IF NOT EXISTS idx_trips_vehicle_departure
    ON trips (vehicle_prefix, departure_at)
    WHERE vehicle_prefix IS NOT NULL AND status = 'scheduled';
