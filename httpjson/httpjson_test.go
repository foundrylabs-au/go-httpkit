package httpjson

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type defaultsRequest struct {
	Mode  string `json:"mode"`
	Count int    `json:"count"`
}

type testValidator struct {
	validateErr error
	errorMap    map[string]string
	mapErr      error
}

func (v *testValidator) ValidateStruct(any) error {
	return v.validateErr
}

func (v *testValidator) MapValidationErrors(error) (map[string]string, error) {
	return v.errorMap, v.mapErr
}

func (r *defaultsRequest) InitDefaults() {
	r.Mode = "default"
}

func TestEncode(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := Encode(recorder, http.StatusCreated, map[string]string{"result": "ok"}); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if recorder.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got, want := recorder.Body.String(), "{\"result\":\"ok\"}\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

type failingResponseWriter struct {
	header http.Header
}

func (w *failingResponseWriter) Header() http.Header {
	return w.header
}

func (w *failingResponseWriter) WriteHeader(int) {}

func (w *failingResponseWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestEncodeReturnsWriteError(t *testing.T) {
	writer := &failingResponseWriter{header: make(http.Header)}
	if err := Encode(writer, http.StatusOK, "value"); err == nil {
		t.Fatal("Encode() error = nil, want write failure")
	}
}

func TestDecodeInitializesDefaultsAndOverlaysBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"count":3}`))
	got, err := Decode[defaultsRequest](req)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if want := (defaultsRequest{Mode: "default", Count: 3}); got != want {
		t.Errorf("Decode() = %+v, want %+v", got, want)
	}
}

func TestDecodeReturnsMalformedJSONError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{"))
	if _, err := Decode[defaultsRequest](req); err == nil {
		t.Fatal("Decode() error = nil, want malformed JSON error")
	}
}

func TestDecodeAndValidate(t *testing.T) {
	t.Run("valid request", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"count":3}`))
		got, errorMap, err := DecodeAndValidate[defaultsRequest](req, &testValidator{})
		if err != nil {
			t.Fatalf("DecodeAndValidate() error = %v", err)
		}
		if errorMap != nil {
			t.Errorf("errorMap = %#v, want nil", errorMap)
		}
		if want := (defaultsRequest{Mode: "default", Count: 3}); got != want {
			t.Errorf("DecodeAndValidate() = %+v, want %+v", got, want)
		}
	})

	t.Run("decode error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{"))
		_, errorMap, err := DecodeAndValidate[defaultsRequest](req, &testValidator{})
		var decodeErr *DecodeError
		if !errors.As(err, &decodeErr) {
			t.Errorf("error = %v, want *DecodeError", err)
		}
		if errorMap == nil {
			t.Error("errorMap = nil, want decode details")
		}
	})

	t.Run("validation error", func(t *testing.T) {
		validationErr := errors.New("validation failed")
		wantMap := map[string]string{"count": "is required"}
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		_, errorMap, err := DecodeAndValidate[defaultsRequest](req, &testValidator{
			validateErr: validationErr,
			errorMap:    wantMap,
		})
		if !errors.Is(err, validationErr) {
			t.Errorf("error = %v, want %v", err, validationErr)
		}
		var typedErr *ValidationError
		if !errors.As(err, &typedErr) {
			t.Errorf("error = %v, want *ValidationError", err)
		}
		if !reflect.DeepEqual(errorMap, wantMap) {
			t.Errorf("errorMap = %#v, want %#v", errorMap, wantMap)
		}
	})

	t.Run("validation mapping error", func(t *testing.T) {
		mapErr := errors.New("mapping failed")
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		_, errorMap, err := DecodeAndValidate[defaultsRequest](req, &testValidator{
			validateErr: errors.New("validation failed"),
			mapErr:      mapErr,
		})
		if !errors.Is(err, mapErr) {
			t.Errorf("error = %v, want %v", err, mapErr)
		}
		if errorMap != nil {
			t.Errorf("errorMap = %#v, want nil", errorMap)
		}
	})

	t.Run("unmapped validation error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		_, errorMap, err := DecodeAndValidate[defaultsRequest](req, &testValidator{
			validateErr: errors.New("unexpected validation error"),
			errorMap:    map[string]string{},
		})
		if err == nil {
			t.Fatal("error = nil, want mapping failure")
		}
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			t.Errorf("error = %v, want mapping failure rather than validation error", err)
		}
		if errorMap != nil {
			t.Errorf("errorMap = %#v, want nil", errorMap)
		}
	})
}

func TestMapDecodeError(t *testing.T) {
	typeErr := &json.UnmarshalTypeError{Value: "string", Type: reflect.TypeOf(0), Field: "count"}
	if got, want := MapDecodeError(typeErr), map[string]string{"count": "must be int"}; !reflect.DeepEqual(got, want) {
		t.Errorf("MapDecodeError() = %#v, want %#v", got, want)
	}
	if got, want := MapDecodeError(errors.New("invalid JSON")), map[string]string{"body": "invalid JSON request body"}; !reflect.DeepEqual(got, want) {
		t.Errorf("MapDecodeError() = %#v, want %#v", got, want)
	}
}
