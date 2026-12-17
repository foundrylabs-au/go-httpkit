package requestscope

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/foundrylabs-au/go-httpkit/middleware"
)

type testState struct {
	value string
}

func TestHandlerFuncAndAdaptHandler(t *testing.T) {
	var called bool
	var gotRequest *http.Request
	var gotLogger *slog.Logger
	handler := HandlerFunc[testState](func(w http.ResponseWriter, r *http.Request, logger *slog.Logger, _ *testState) {
		called = true
		gotRequest = r
		gotLogger = logger
		w.WriteHeader(http.StatusAccepted)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	AdaptHandler(handler, logger, &testState{}).ServeHTTP(recorder, req)

	if !called {
		t.Fatal("handler was not called")
	}
	if gotRequest != req {
		t.Error("handler received a different request")
	}
	if gotLogger != logger {
		t.Error("handler received a different logger")
	}
	if recorder.Code != http.StatusAccepted {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusAccepted)
	}
}

func TestMiddlewareChainOrder(t *testing.T) {
	var events []string
	middlewareFor := func(name string) middleware.Middleware[Handler[testState]] {
		return func(next Handler[testState]) Handler[testState] {
			return HandlerFunc[testState](func(w http.ResponseWriter, r *http.Request, logger *slog.Logger, state *testState) {
				events = append(events, name+" before")
				next.ServeHTTPWithRequestScope(w, r, logger, state)
				events = append(events, name+" after")
			})
		}
	}
	finalHandler := HandlerFunc[testState](func(_ http.ResponseWriter, _ *http.Request, _ *slog.Logger, _ *testState) {
		events = append(events, "handler")
	})

	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	handler := middleware.Chain[Handler[testState]](
		middlewareFor("first"),
		middlewareFor("second"),
	)(finalHandler)
	AdaptHandler(handler, logger, &testState{}).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil),
	)

	want := []string{"first before", "second before", "handler", "second after", "first after"}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("middleware events = %#v, want %#v", events, want)
	}
}
