package domain

import "time"

// IntervalsOverlap verifica se dois intervalos semiabertos [startA, endA) e [startB, endB) se sobrepõem.
func IntervalsOverlap(startA, endA, startB, endB time.Time) bool {
	return startA.Before(endB) && startB.Before(endA)
}

// DriverRestSatisfied verifica se duas viagens distintas respeitam o descanso mínimo em ambos os sentidos.
// Igualdade exata (chegada + descanso == partida) é permitida.
func DriverRestSatisfied(depA, arrA, depB, arrB time.Time, minRest time.Duration) bool {
	aBeforeB := !arrA.Add(minRest).After(depB)
	bBeforeA := !arrB.Add(minRest).After(depA)
	return aBeforeB || bBeforeA
}
