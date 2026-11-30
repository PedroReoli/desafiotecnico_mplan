package config

import "testing"

func TestLoadConfigDefaultsAndValidation(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("esperava erro quando DATABASE_URL está vazio")
	}

	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/test?sslmode=disable")
	t.Setenv("MIN_DRIVER_REST_HOURS", "10")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("erro inesperado ao carregar config: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("esperava porta padrão 8080, obtido %s", cfg.Port)
	}
	if cfg.MinDriverRest.Hours() != 10 {
		t.Fatalf("esperava descanso de 10h, obtido %v", cfg.MinDriverRest)
	}

	t.Setenv("MIN_DRIVER_REST_HOURS", "-1")
	if _, err := Load(); err == nil {
		t.Fatal("esperava erro para MIN_DRIVER_REST_HOURS negativo")
	}
}
