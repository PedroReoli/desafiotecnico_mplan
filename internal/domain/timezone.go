package domain

import (
	"fmt"
	"time"
)

const LocalDateTimeLayout = "2006-01-02T15:04:05"
const LocalDateLayout = "2006-01-02"

// ParseLocalDateTimeStrict converte uma data/hora local sem offset (YYYY-MM-DDTHH:mm:ss)
// no fuso IANA informado para instante UTC, rejeitando horários inexistentes ou ambíguos (DST).
func ParseLocalDateTimeStrict(raw, ianaTZ string) (time.Time, error) {
	if len(raw) != len(LocalDateTimeLayout) {
		return time.Time{}, fmt.Errorf("formato esperado YYYY-MM-DDTHH:mm:ss")
	}

	loc, err := time.LoadLocation(ianaTZ)
	if err != nil {
		return time.Time{}, fmt.Errorf("timezone IANA inválido %q: %w", ianaTZ, err)
	}

	parsed, err := time.ParseInLocation(LocalDateTimeLayout, raw, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("data/hora local inválida: %w", err)
	}

	// Verifica horário inexistente (gap de início de horário de verão):
	// o round-trip no fuso local deve reproduzir exatamente a string original.
	if parsed.In(loc).Format(LocalDateTimeLayout) != raw {
		return time.Time{}, fmt.Errorf("horário local inexistente no fuso %s: %s", ianaTZ, raw)
	}

	// Verifica horário ambíguo (sobreposição de fim de horário de verão):
	// testa offsets vizinhos em uma janela de +/- 2 horas para detectar se outro instante UTC
	// produz exatamente a mesma representação de relógio local.
	_, baseOff := parsed.Zone()
	for _, delta := range []time.Duration{-2 * time.Hour, -time.Hour, time.Hour, 2 * time.Hour} {
		_, neighborOff := parsed.Add(delta).In(loc).Zone()
		if neighborOff == baseOff {
			continue
		}
		candidate := time.Date(
			parsed.Year(), parsed.Month(), parsed.Day(),
			parsed.Hour(), parsed.Minute(), parsed.Second(), 0,
			time.FixedZone("", neighborOff),
		).In(loc)
		if !candidate.Equal(parsed) && candidate.Format(LocalDateTimeLayout) == raw {
			return time.Time{}, fmt.Errorf("horário local ambíguo no fuso %s: %s", ianaTZ, raw)
		}
	}

	return parsed.UTC(), nil
}

// ParseRFC3339Strict exige timestamp com offset explícito (Z ou ±HH:MM).
func ParseRFC3339Strict(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, fmt.Errorf("timestamp obrigatório")
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("timestamp RFC3339 inválido: %w", err)
	}
	return t.UTC(), nil
}

// ParseDateStrict valida data civil estrita no formato AAAA-MM-DD.
func ParseDateStrict(raw string) (time.Time, error) {
	if len(raw) != len(LocalDateLayout) {
		return time.Time{}, fmt.Errorf("formato de data esperado AAAA-MM-DD")
	}
	d, err := time.Parse(LocalDateLayout, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("data inválida: %w", err)
	}
	return d, nil
}
