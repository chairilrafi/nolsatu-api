// Package validate centralizes request-struct validation so every module
// returns identical error envelopes instead of copy-pasting validateStruct.
package validate

import (
	"github.com/go-playground/validator/v10"

	"nolsatu-api/internal/platform/httpserver"
)

// Validator is the shared validator instance (safe for concurrent use).
var Validator = validator.New()

// Struct validates v and converts validator errors into a BadRequest AppError.
func Struct(v any) error {
	err := Validator.Struct(v)
	if err == nil {
		return nil
	}
	if _, ok := err.(*validator.InvalidValidationError); ok {
		return httpserver.BadRequest("Invalid request")
	}
	for _, e := range err.(validator.ValidationErrors) {
		return httpserver.BadRequest("Validation failed on field '" + e.Field() + "': " + e.Tag())
	}
	return httpserver.BadRequest("Invalid request")
}
