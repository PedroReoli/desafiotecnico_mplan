package domain

import "errors"

var (
	ErrNotFound          = errors.New("recurso não encontrado")
	ErrValidation        = errors.New("dados inválidos")
	ErrConflict          = errors.New("conflito de negócio")
	ErrVersionConflict   = errors.New("conflito de versão")
	ErrTripCancelled     = errors.New("viagem cancelada")
	ErrGarageMismatch    = errors.New("recurso não pertence à garagem da viagem")
	ErrScheduleConflict  = errors.New("conflito de horário")
	ErrInsufficientRest  = errors.New("descanso mínimo insuficiente")
	ErrExportLimitExceed = errors.New("valor excede o limite do layout de exportação")
)

// AppError carrega código estruturado e detalhes seguros para exposição HTTP.
type AppError struct {
	Code    string
	Message string
	Err     error
	Details map[string]any
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError cria um erro de domínio estruturado.
func NewAppError(err error, code, message string, details map[string]any) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
		Details: details,
	}
}
