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
