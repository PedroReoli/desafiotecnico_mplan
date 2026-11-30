package domain

import (
	"testing"
	"time"
)

func TestIntervalsOverlap(t *testing.T) {
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	// [10:00, 12:00) e [12:00, 14:00) não se sobrepõem
	if IntervalsOverlap(base, base.Add(2*time.Hour), base.Add(2*time.Hour), base.Add(4*time.Hour)) {
		t.Fatal("intervalos adjacentes não devem se sobrepor")
	}
	// [10:00, 12:00) e [11:59, 14:00) se sobrepõem
	if !IntervalsOverlap(base, base.Add(2*time.Hour), base.Add(119*time.Minute), base.Add(4*time.Hour)) {
		t.Fatal("intervalos com 1 minuto de interseção devem se sobrepor")
	}
}

func TestDriverRestSatisfied(t *testing.T) {
	rest := 8 * time.Hour
	depA := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	arrA := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	// 7h59 de descanso -> rejeita
	depBTooSoon := arrA.Add(7*time.Hour + 59*time.Minute)
	arrBTooSoon := depBTooSoon.Add(2 * time.Hour)
	if DriverRestSatisfied(depA, arrA, depBTooSoon, arrBTooSoon, rest) {
		t.Fatal("descanso de 7h59 não deve ser permitido")
	}

	// Exatamente 8h00 de descanso -> permite
	depBExact := arrA.Add(8 * time.Hour)
	arrBExact := depBExact.Add(2 * time.Hour)
	if !DriverRestSatisfied(depA, arrA, depBExact, arrBExact, rest) {
		t.Fatal("descanso exato de 8h00 deve ser permitido")
	}

	// Sentido inverso: viagem B termina exatamente 8h antes de A começar
	arrBBefore := depA.Add(-8 * time.Hour)
	depBBefore := arrBBefore.Add(-2 * time.Hour)
	if !DriverRestSatisfied(depA, arrA, depBBefore, arrBBefore, rest) {
		t.Fatal("descanso exato de 8h00 no sentido inverso deve ser permitido")
	}
}
