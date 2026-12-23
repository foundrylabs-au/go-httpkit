package httpjson

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// HasDefaults lets request structs initialize non-zero defaults before decoding.
type HasDefaults interface {
	InitDefaults()
}

// StructValidator validates request structs and maps validation errors to fields.
type StructValidator interface {
	ValidateStruct(value any) error
	// MapValidationErrors must return an error if err cannot be mapped.
	MapValidationErrors(err error) (map[string]string, error)
}

// DecodeError identifies a request body decoding failure.
type DecodeError struct {
	Err error
}

func (e *DecodeError) Error() string {
	return "decode request body: " + e.Err.Error()
}

func (e *DecodeError) Unwrap() error {
	return e.Err
}

// ValidationError identifies a request struct validation failure.
type ValidationError struct {
	Err error
}

func (e *ValidationError) Error() string {
	return "validate request body: " + e.Err.Error()
}

func (e *ValidationError) Unwrap() error {
	return e.Err
}

func Encode[T any](w http.ResponseWriter, status int, value T) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return err
	}
	return nil
}

// Decode decodes a JSON request body into a value of type T.
func Decode[T any](r *http.Request) (T, error) {
	var value T
	if defaults, ok := any(&value).(HasDefaults); ok {
		defaults.InitDefaults()
	}
	if err := json.NewDecoder(r.Body).Decode(&value); err != nil {
		return value, err
	}
	return value, nil
}

// DecodeAndValidate decodes a request body into a struct and validates it.
// Decode and validation failures are returned as DecodeError and ValidationError,
// respectively. Validation errors with no mapped field errors fail mapping.
func DecodeAndValidate[T any](r *http.Request, validator StructValidator) (T, map[string]string, error) {
	value, err := Decode[T](r)
	if err != nil {
		return value, MapDecodeError(err), &DecodeError{Err: err}
	}
	if err := validator.ValidateStruct(value); err != nil {
		errorMap, mapErr := validator.MapValidationErrors(err)
		if mapErr != nil {
			return value, nil, mapErr
		}
		if len(errorMap) == 0 {
			return value, nil, fmt.Errorf("validation failed but no field errors were mapped")
		}
		return value, errorMap, &ValidationError{Err: err}
	}
	return value, nil, nil
}

func MapDecodeError(err error) map[string]string {
	if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		field := typeErr.Field
		if field == "" {
			field = "body"
		}
		return map[string]string{
			field: fmt.Sprintf("must be %s", typeErr.Type.String()),
		}
	}
	return map[string]string{
		"body": "invalid JSON request body",
	}
}
