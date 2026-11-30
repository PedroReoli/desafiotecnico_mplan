package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	terminalCodeRegex = regexp.MustCompile(`^[A-Z]{3}$`)
	driverRegRegex    = regexp.MustCompile(`^[0-9]{1,8}$`)
)

// IsASCIIPrintable verifica se a string contém apenas caracteres ASCII imprimíveis (0x20..0x7E).
func IsASCIIPrintable(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b > 0x7E {
			return false
		}
	}
	return true
}

// ValidateASCIIField valida obrigatoriedade, tamanho máximo e caracteres ASCII imprimíveis.
func ValidateASCIIField(name, val string, maxLen int) error {
	if strings.TrimSpace(val) == "" {
		return fmt.Errorf("%s é obrigatório", name)
	}
	if !IsASCIIPrintable(val) {
		return fmt.Errorf("%s deve conter apenas caracteres ASCII imprimíveis", name)
	}
	if len(val) > maxLen {
		return fmt.Errorf("%s excede o limite de %d caracteres", name, maxLen)
	}
	return nil
}

// ValidateTerminalCode valida código de terminal com 3 letras maiúsculas ASCII.
func ValidateTerminalCode(name, code string) error {
	if !terminalCodeRegex.MatchString(code) {
		return fmt.Errorf("%s deve ter exatamente 3 letras maiúsculas", name)
	}
	return nil
}

// ValidateDriverRegistration valida matrícula numérica de 1 a 8 dígitos.
func ValidateDriverRegistration(reg string) error {
	if !driverRegRegex.MatchString(reg) {
		return fmt.Errorf("driver_registration deve conter de 1 a 8 dígitos numéricos")
	}
	return nil
}

// ComputeSyncPayloadHash gera o hash SHA-256 canônico dos campos recebidos do sistema legado.
// O status operacional local não entra no hash quando preservado, apenas os campos normalizados do payload.
func ComputeSyncPayloadHash(
	externalID, garageCode, lineCode, origin, destination string,
	departureUTC, arrivalUTC time.Time,
	status TripStatus,
	updatedAtUTC time.Time,
) string {
	canonical := strings.Join([]string{
		externalID,
		garageCode,
		lineCode,
		origin,
		destination,
		departureUTC.UTC().Format(time.RFC3339Nano),
		arrivalUTC.UTC().Format(time.RFC3339Nano),
		string(status),
		updatedAtUTC.UTC().Format(time.RFC3339Nano),
	}, "|")
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])
}
