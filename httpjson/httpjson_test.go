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

func TestMapDecodeError(t *testing.T) {
	typeErr := &json.UnmarshalTypeError{Value: "string", Type: reflect.TypeOf(0), Field: "count"}
	if got, want := MapDecodeError(typeErr), map[string]string{"count": "must be int"}; !reflect.DeepEqual(got, want) {
		t.Errorf("MapDecodeError() = %#v, want %#v", got, want)
	}
	if got, want := MapDecodeError(errors.New("invalid JSON")), map[string]string{"body": "invalid JSON request body"}; !reflect.DeepEqual(got, want) {
		t.Errorf("MapDecodeError() = %#v, want %#v", got, want)
	}
}
