package typederror

import "errors"

type TypedError struct {
	Kind   error
	Detail string
	Cause  error
}

func (e *TypedError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Kind == nil {
		if e.Detail != "" {
			return "typed error: " + e.Detail
		}
		return "typed error: missing kind"
	}
	if e.Detail != "" {
		return e.Kind.Error() + ": " + e.Detail
	}
	return e.Kind.Error()
}

func (e *TypedError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func (e *TypedError) Is(target error) bool {
	if e == nil {
		return false
	}
	return errors.Is(e.Kind, target)
}
