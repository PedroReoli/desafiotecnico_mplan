package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config centraliza as configurações da aplicação carregadas via variáveis de ambiente.
type Config struct {
	Port               string
	DatabaseURL        string
	MinDriverRest      time.Duration
	DBLockTimeout      time.Duration
	DBStatementTimeout time.Duration
	RunMigrations      bool
	RunSeeds           bool
	MigrationsDir      string
	SeedsDir           string
}

// Load lê as variáveis de ambiente e aplica valores padrão seguros para desenvolvimento.
func Load() (Config, error) {
	cfg := Config{
		Port:               getEnvOrDefault("PORT", "8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		MinDriverRest:      8 * time.Hour,
		DBLockTimeout:      5 * time.Second,
		DBStatementTimeout: 15 * time.Second,
		RunMigrations:      getEnvBool("RUN_MIGRATIONS", true),
		RunSeeds:           getEnvBool("RUN_SEEDS", true),
		MigrationsDir:      getEnvOrDefault("MIGRATIONS_DIR", "migrations"),
		SeedsDir:           getEnvOrDefault("SEEDS_DIR", "seeds"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL é obrigatório")
	}

	if raw := os.Getenv("MIN_DRIVER_REST_HOURS"); raw != "" {
		hours, err := strconv.ParseFloat(raw, 64)
		if err != nil || hours < 0 {
			return Config{}, fmt.Errorf("MIN_DRIVER_REST_HOURS inválido: %q", raw)
		}
		cfg.MinDriverRest = time.Duration(hours * float64(time.Hour))
	}

	if raw := os.Getenv("DB_LOCK_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("DB_LOCK_TIMEOUT inválido: %q", raw)
		}
		cfg.DBLockTimeout = d
	}

	if raw := os.Getenv("DB_STATEMENT_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("DB_STATEMENT_TIMEOUT inválido: %q", raw)
		}
		cfg.DBStatementTimeout = d
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
