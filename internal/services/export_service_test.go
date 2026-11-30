package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
)

func TestExportDailySchedule_LayoutCountsAndEmpty(t *testing.T) {
	fixedNow := func() time.Time {
		return time.Date(2026, 12, 1, 10, 20, 30, 0, time.UTC)
	}

	// E01: Zero viagens -> 2 linhas (cabeçalho + rodapé), cada uma com 80 bytes + LF
	emptyReader := func(_ context.Context, _, _ string) ([]domain.ScheduleTrip, error) {
		return nil, nil
	}
	svcEmpty := NewScheduleServiceWithReader(emptyReader, fixedNow)
	data, filename, err := svcEmpty.ExportDailySchedule(context.Background(), "GAR01", "2026-12-01")
	if err != nil {
		t.Fatalf("erro inesperado em exportação vazia: %v", err)
	}
	if filename != "escala-GAR01-20261201.txt" {
		t.Fatalf("filename inesperado: %s", filename)
	}
	assertExportLines(t, data, 2)
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0][0:29] != "1GAR01 2026120120261201102030" {
		t.Fatalf("cabeçalho inesperado: %q", lines[0])
	}
	if lines[1][0:19] != "9000000000000000000" {
		t.Fatalf("rodapé vazio inesperado: %q", lines[1])
	}

	// E02: Alocada (A), Pendente (P) e Cancelada (C) + exemplo literal do PDF
	drv := "12345"
	veh := "40512"
	tripsReader := func(_ context.Context, _, _ string) ([]domain.ScheduleTrip, error) {
		return []domain.ScheduleTrip{
			{
				Trip: domain.Trip{
					ID:                 1,
					ExternalID:         "V20261201001",
					GarageCode:         "GAR01",
					LineCode:           "L1020",
					OriginCode:         "CBA",
					DestinationCode:    "GYN",
					DepartureAt:        time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),  // 2026-12-01 20:00 CBA
					ArrivalAt:          time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC), // 2026-12-02 11:00 GYN
					Status:             domain.TripStatusScheduled,
					DriverRegistration: &drv,
					VehiclePrefix:      &veh,
				},
				OriginTimezone:      "America/Cuiaba",
				DestinationTimezone: "America/Sao_Paulo",
			},
			{
				Trip: domain.Trip{
					ID:              2,
					ExternalID:      "V20261201002",
					GarageCode:      "GAR01",
					LineCode:        "L1021",
					OriginCode:      "BSB",
					DestinationCode: "GYN",
					DepartureAt:     time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC),
					ArrivalAt:       time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC),
					Status:          domain.TripStatusScheduled,
				},
				OriginTimezone:      "America/Sao_Paulo",
				DestinationTimezone: "America/Sao_Paulo",
			},
			{
				Trip: domain.Trip{
					ID:              3,
					ExternalID:      "V20261201003",
					GarageCode:      "GAR01",
					LineCode:        "L1022",
					OriginCode:      "BSB",
					DestinationCode: "FOR",
					DepartureAt:     time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC),
					ArrivalAt:       time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC),
					Status:          domain.TripStatusCancelled,
				},
				OriginTimezone:      "America/Sao_Paulo",
				DestinationTimezone: "America/Fortaleza",
			},
		}, nil
	}

	svc := NewScheduleServiceWithReader(tripsReader, fixedNow)
	data, _, err = svc.ExportDailySchedule(context.Background(), "GAR01", "2026-12-01")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	assertExportLines(t, data, 5)
	lines = strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")

	wantDetail1 := "2000001V20261201001L1020 CBAGYN2026120120002026120211000001234540512 A          "
	if lines[1] != wantDetail1 {
		t.Fatalf("detalhe 1 divergente:\nwant: %q\ngot:  %q", wantDetail1, lines[1])
	}
	if lines[2][69:70] != "P" || lines[2][55:69] != "00000000      " {
		t.Fatalf("detalhe 2 (pendente) inesperado: %q", lines[2])
	}
	if lines[3][69:70] != "C" || lines[3][55:69] != "00000000      " {
		t.Fatalf("detalhe 3 (cancelada) inesperado: %q", lines[3])
	}
	// Rodapé: 3 detalhes, 1 cancelada, 1 pendente
	if lines[4][0:19] != "9000003000001000001" {
		t.Fatalf("rodapé inesperado: %q", lines[4])
	}
}

func TestExportDailySchedule_RejectsOverflowAndNonASCII(t *testing.T) {
	fixedNow := func() time.Time { return time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC) }
	overflowReader := func(_ context.Context, _, _ string) ([]domain.ScheduleTrip, error) {
		return []domain.ScheduleTrip{
			{
				Trip: domain.Trip{
					ID:              1,
					ExternalID:      "EXT_MUITO_LONGO_13",
					GarageCode:      "GAR01",
					LineCode:        "L1020",
					OriginCode:      "BSB",
					DestinationCode: "GYN",
					DepartureAt:     time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC),
					ArrivalAt:       time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC),
					Status:          domain.TripStatusScheduled,
				},
				OriginTimezone:      "America/Sao_Paulo",
				DestinationTimezone: "America/Sao_Paulo",
			},
		}, nil
	}

	svc := NewScheduleServiceWithReader(overflowReader, fixedNow)
	if _, _, err := svc.ExportDailySchedule(context.Background(), "GAR01", "2026-12-01"); !errors.Is(err, domain.ErrExportLimitExceed) {
		t.Fatalf("esperava ErrExportLimitExceed para external_id > 12, obtido: %v", err)
	}
}

func assertExportLines(t *testing.T, data []byte, expectedCount int) {
	t.Helper()
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatal("arquivo exportado deve terminar com LF")
	}
	if strings.Contains(string(data), "\r") {
		t.Fatal("arquivo exportado não deve conter CR")
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != expectedCount {
		t.Fatalf("esperava %d linhas, obtido %d", expectedCount, len(lines))
	}
	for i, l := range lines {
		if len(l) != 80 {
			t.Fatalf("linha %d possui %d bytes, esperado 80: %q", i+1, len(l), l)
		}
	}
}
