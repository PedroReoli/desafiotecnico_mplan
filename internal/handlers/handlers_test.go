package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
	"github.com/mplan/escala-viagens/internal/services"
)

func TestSyncHandler_InvalidJSON(t *testing.T) {
	svc := services.NewSyncServiceWithRunner(func(context.Context, func(services.SyncTx) error) error {
		return nil
	}, 8*time.Hour)
	h := NewSyncHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/sync/trips", strings.NewReader(`{"invalid":`))
	rec := httptest.NewRecorder()
	h.SyncTrips(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, obtido %d", rec.Code)
	}
}

func TestTripHandler_InvalidID(t *testing.T) {
	svc := services.NewAllocationServiceWithRunner(func(context.Context, func(services.AllocationTx) error) error {
		return nil
	}, 8*time.Hour)
	h := NewTripHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /trips/{id}/allocate", h.Allocate)

	req := httptest.NewRequest(http.MethodPost, "/trips/abc/allocate", strings.NewReader(`{"driver_registration":"12345","vehicle_prefix":"40512"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para id inválido, obtido %d", rec.Code)
	}
}

func TestGarageHandler_ExportHeaders(t *testing.T) {
	svc := services.NewScheduleServiceWithReader(
		func(context.Context, string, string) ([]domain.ScheduleTrip, error) { return nil, nil },
		func() time.Time { return time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC) },
	)
	h := NewGarageHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /garages/{code}/export", h.Export)

	req := httptest.NewRequest(http.MethodGet, "/garages/GAR01/export?date=2026-12-01", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, obtido %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=us-ascii" {
		t.Fatalf("Content-Type inesperado: %s", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "escala-GAR01-20261201.txt") {
		t.Fatalf("Content-Disposition inesperado: %s", cd)
	}
}
