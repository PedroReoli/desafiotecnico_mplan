package domain

import (
	"testing"
	"time"
)

func TestParseLocalDateTimeStrict_TimezonesAndMidnight(t *testing.T) {
	// CBA (UTC-4) -> GYN (UTC-3): 2026-12-01T20:00:00 em CBA = 2026-12-02T00:00:00Z
	depUTC, err := ParseLocalDateTimeStrict("2026-12-01T20:00:00", "America/Cuiaba")
	if err != nil {
		t.Fatalf("erro inesperado em CBA: %v", err)
	}
	wantDep := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	if !depUTC.Equal(wantDep) {
		t.Fatalf("esperava %v, obtido %v", wantDep, depUTC)
	}

	// 2026-12-02T11:00:00 em GYN (UTC-3) = 2026-12-02T14:00:00Z
	arrUTC, err := ParseLocalDateTimeStrict("2026-12-02T11:00:00", "America/Sao_Paulo")
	if err != nil {
		t.Fatalf("erro inesperado em GYN: %v", err)
	}
	wantArr := time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC)
	if !arrUTC.Equal(wantArr) {
		t.Fatalf("esperava %v, obtido %v", wantArr, arrUTC)
	}
}

func TestParseLocalDateTimeStrict_DSTNonExistentAndAmbiguous(t *testing.T) {
	// Horário inexistente em America/Sao_Paulo (início do horário de verão em 2018-11-04 00:00 -> 01:00)
	if _, err := ParseLocalDateTimeStrict("2018-11-04T00:30:00", "America/Sao_Paulo"); err == nil {
		t.Fatal("esperava erro para horário local inexistente em America/Sao_Paulo (2018-11-04T00:30:00)")
	}

	// Horário ambíguo em America/Sao_Paulo (fim do horário de verão em 2019-02-17 00:00 -> 23:00 do dia 16)
	if _, err := ParseLocalDateTimeStrict("2019-02-16T23:30:00", "America/Sao_Paulo"); err == nil {
		t.Fatal("esperava erro para horário local ambíguo em America/Sao_Paulo (2019-02-16T23:30:00)")
	}
}

func TestParseRFC3339Strict(t *testing.T) {
	if _, err := ParseRFC3339Strict("2026-11-30T14:05:00"); err == nil {
		t.Fatal("esperava erro para timestamp sem offset")
	}
	got, err := ParseRFC3339Strict("2026-11-30T14:05:00-03:00")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	want := time.Date(2026, 11, 30, 17, 5, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("esperava %v, obtido %v", want, got)
	}
}
