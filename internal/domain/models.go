package domain

import "time"

// TripStatus representa os estados operacionais persistidos de uma viagem.
type TripStatus string

const (
	TripStatusScheduled TripStatus = "scheduled"
	TripStatusCancelled TripStatus = "cancelled"
)

// Garage representa uma garagem operacional.
type Garage struct {
	Code string
	Name string
}

// Driver representa um motorista vinculado a uma garagem.
type Driver struct {
	Registration string
	Name         string
	GarageCode   string
}

// Vehicle representa um veículo vinculado a uma garagem.
type Vehicle struct {
	Prefix     string
	GarageCode string
}

// Terminal representa um terminal rodoviário com código IATA/3 letras e fuso IANA.
type Terminal struct {
	Code     string
	City     string
	Timezone string
}

// Trip representa uma viagem sincronizada e sua eventual alocação atual.
type Trip struct {
	ID                 int64
	ExternalID         string
	GarageCode         string
	LineCode           string
	OriginCode         string
	DestinationCode    string
	DepartureAt        time.Time
	ArrivalAt          time.Time
	Status             TripStatus
	SourceUpdatedAt    time.Time
	SourcePayloadHash  string
	DriverRegistration *string
	VehiclePrefix      *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// ScheduleTrip agrega uma viagem aos fusos IANA de origem e destino para escala e exportação.
type ScheduleTrip struct {
	Trip
	OriginTimezone      string
	DestinationTimezone string
}
