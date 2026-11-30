package services

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mplan/escala-viagens/internal/domain"
)

const exportLineLength = 80

// ExportDailySchedule gera o arquivo posicional de 80 caracteres por linha em buffer antes de responder.
func (s *ScheduleService) ExportDailySchedule(ctx context.Context, garageCode, dateStr string) ([]byte, string, error) {
	if err := domain.ValidateASCIIField("garage_code", garageCode, 6); err != nil {
		return nil, "", domain.NewAppError(domain.ErrValidation, "invalid_garage_code", err.Error(), nil)
	}
	parsedDate, err := domain.ParseDateStrict(dateStr)
	if err != nil {
		return nil, "", domain.NewAppError(domain.ErrValidation, "invalid_date", "parâmetro date deve estar no formato AAAA-MM-DD", nil)
	}

	trips, err := s.readSchedule(ctx, garageCode, dateStr)
	if err != nil {
		return nil, "", err
	}

	if len(trips) > 999999 {
		return nil, "", domain.NewAppError(domain.ErrExportLimitExceed, "export_limit_exceeded", "quantidade de viagens excede o limite de 999999 registros", nil)
	}

	dateCompact := parsedDate.Format("20060102")
	generatedAt := s.nowUTC().UTC().Format("20060102150405")

	var buf bytes.Buffer

	header, err := buildHeaderLine(garageCode, dateCompact, generatedAt)
	if err != nil {
		return nil, "", err
	}
	if err := writeValidatedLine(&buf, header); err != nil {
		return nil, "", err
	}

	var cancelledCount, pendingCount int
	for idx, t := range trips {
		seq := idx + 1
		origLoc, err := time.LoadLocation(t.OriginTimezone)
		if err != nil {
			return nil, "", fmt.Errorf("load origin timezone %s: %w", t.OriginTimezone, err)
		}
		destLoc, err := time.LoadLocation(t.DestinationTimezone)
		if err != nil {
			return nil, "", fmt.Errorf("load destination timezone %s: %w", t.DestinationTimezone, err)
		}

		situation := "P"
		driverReg := "00000000"
		vehiclePrefix := ""
		if t.Status == domain.TripStatusCancelled {
			situation = "C"
			cancelledCount++
		} else if t.DriverRegistration != nil && t.VehiclePrefix != nil {
			situation = "A"
			driverReg = *t.DriverRegistration
			vehiclePrefix = *t.VehiclePrefix
		} else {
			pendingCount++
		}

		depLocal := t.DepartureAt.In(origLoc).Format("200601021504")
		arrLocal := t.ArrivalAt.In(destLoc).Format("200601021504")

		detail, err := buildDetailLine(
			seq, t.ExternalID, t.LineCode, t.OriginCode, t.DestinationCode,
			depLocal, arrLocal, driverReg, vehiclePrefix, situation,
		)
		if err != nil {
			return nil, "", err
		}
		if err := writeValidatedLine(&buf, detail); err != nil {
			return nil, "", err
		}
	}

	footer, err := buildFooterLine(len(trips), cancelledCount, pendingCount)
	if err != nil {
		return nil, "", err
	}
	if err := writeValidatedLine(&buf, footer); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("escala-%s-%s.txt", garageCode, dateCompact)
	return buf.Bytes(), filename, nil
}

func buildHeaderLine(garageCode, dateCompact, generatedAt string) (string, error) {
	f1 := "1"
	f2, err := formatAlpha("garage_code", garageCode, 6)
	if err != nil {
		return "", err
	}
	f3, err := formatNumeric("date", dateCompact, 8)
	if err != nil {
		return "", err
	}
	f4, err := formatNumeric("generated_at", generatedAt, 14)
	if err != nil {
		return "", err
	}
	f5 := strings.Repeat(" ", 51)
	return f1 + f2 + f3 + f4 + f5, nil
}

func buildDetailLine(seq int, externalID, lineCode, origin, destination, depLocal, arrLocal, driverReg, vehiclePrefix, situation string) (string, error) {
	f1 := "2"
	f2, err := formatNumeric("seq", strconv.Itoa(seq), 6)
	if err != nil {
		return "", err
	}
	f3, err := formatAlpha("external_id", externalID, 12)
	if err != nil {
		return "", err
	}
	f4, err := formatAlpha("line_code", lineCode, 6)
	if err != nil {
		return "", err
	}
	f5, err := formatAlpha("origin", origin, 3)
	if err != nil {
		return "", err
	}
	f6, err := formatAlpha("destination", destination, 3)
	if err != nil {
		return "", err
	}
	f7, err := formatNumeric("departure", depLocal, 12)
	if err != nil {
		return "", err
	}
	f8, err := formatNumeric("arrival", arrLocal, 12)
	if err != nil {
		return "", err
	}
	f9, err := formatNumeric("driver_registration", driverReg, 8)
	if err != nil {
		return "", err
	}
	f10, err := formatAlpha("vehicle_prefix", vehiclePrefix, 6)
	if err != nil {
		return "", err
	}
	f11, err := formatAlpha("situation", situation, 1)
	if err != nil {
		return "", err
	}
	f12 := strings.Repeat(" ", 10)
	return f1 + f2 + f3 + f4 + f5 + f6 + f7 + f8 + f9 + f10 + f11 + f12, nil
}

func buildFooterLine(total, cancelled, pending int) (string, error) {
	f1 := "9"
	f2, err := formatNumeric("total", strconv.Itoa(total), 6)
	if err != nil {
		return "", err
	}
	f3, err := formatNumeric("cancelled", strconv.Itoa(cancelled), 6)
	if err != nil {
		return "", err
	}
	f4, err := formatNumeric("pending", strconv.Itoa(pending), 6)
	if err != nil {
		return "", err
	}
	f5 := strings.Repeat(" ", 61)
	return f1 + f2 + f3 + f4 + f5, nil
}

func formatNumeric(field, val string, width int) (string, error) {
	for i := 0; i < len(val); i++ {
		if val[i] < '0' || val[i] > '9' {
			return "", domain.NewAppError(domain.ErrExportLimitExceed, "export_invalid_numeric", fmt.Sprintf("campo %s contém caractere não numérico", field), nil)
		}
	}
	if len(val) > width {
		return "", domain.NewAppError(domain.ErrExportLimitExceed, "export_limit_exceeded", fmt.Sprintf("campo %s excede largura %d", field, width), nil)
	}
	return strings.Repeat("0", width-len(val)) + val, nil
}

func formatAlpha(field, val string, width int) (string, error) {
	if !domain.IsASCIIPrintable(val) {
		return "", domain.NewAppError(domain.ErrExportLimitExceed, "export_non_ascii", fmt.Sprintf("campo %s contém caracteres fora do padrão ASCII", field), nil)
	}
	if len(val) > width {
		return "", domain.NewAppError(domain.ErrExportLimitExceed, "export_limit_exceeded", fmt.Sprintf("campo %s excede largura %d", field, width), nil)
	}
	return val + strings.Repeat(" ", width-len(val)), nil
}

func writeValidatedLine(buf *bytes.Buffer, line string) error {
	if len(line) != exportLineLength {
		return domain.NewAppError(domain.ErrExportLimitExceed, "export_invalid_line_length", fmt.Sprintf("linha gerada possui %d bytes, esperado %d", len(line), exportLineLength), nil)
	}
	if !domain.IsASCIIPrintable(line) {
		return domain.NewAppError(domain.ErrExportLimitExceed, "export_non_ascii", "linha gerada contém caractere não ASCII", nil)
	}
	buf.WriteString(line)
	buf.WriteByte('\n')
	return nil
}
