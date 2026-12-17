package typederror

import (
	"errors"
	"testing"
)

func TestTypedErrorErrorHandlesNilKind(t *testing.T) {
	tests := []struct {
		name string
		err  *TypedError
		want string
	}{
		{
			name: "nil kind without detail",
			err:  &TypedError{},
			want: "typed error: missing kind",
		},
		{
			name: "nil kind with detail",
			err:  &TypedError{Detail: "invalid configuration"},
			want: "typed error: invalid configuration",
		},
		{
			name: "nil receiver",
			want: "<nil>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTypedErrorNilReceiverUnwrapAndIs(t *testing.T) {
	var err *TypedError
	target := errors.New("target")

	if got := err.Unwrap(); got != nil {
		t.Errorf("Unwrap() = %v, want nil", got)
	}
	if errors.Is(err, target) {
		t.Error("errors.Is(nil TypedError, target) = true, want false")
	}
}
