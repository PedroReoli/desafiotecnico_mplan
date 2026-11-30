-- Reversão da migration 0001 (uso exclusivo em ambiente isolado)
DROP INDEX IF EXISTS idx_trips_vehicle_departure;
DROP INDEX IF EXISTS idx_trips_driver_departure;
DROP INDEX IF EXISTS idx_trips_garage_departure;

DROP TABLE IF EXISTS trips;
DROP TABLE IF EXISTS terminals;
DROP TABLE IF EXISTS vehicles;
DROP TABLE IF EXISTS drivers;
DROP TABLE IF EXISTS garages;
