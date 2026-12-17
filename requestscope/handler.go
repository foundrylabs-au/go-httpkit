package requestscope

import (
	"log/slog"
	"net/http"
)

// Handler is an HTTP handler that receives request-scoped dependencies.
type Handler[T any] interface {
	ServeHTTPWithRequestScope(http.ResponseWriter, *http.Request, *slog.Logger, *T)
}

// HandlerFunc adapts a function to a Handler.
type HandlerFunc[T any] func(
	w http.ResponseWriter,
	r *http.Request,
	logger *slog.Logger,
	state *T,
)

func (f HandlerFunc[T]) ServeHTTPWithRequestScope(w http.ResponseWriter, r *http.Request, logger *slog.Logger, state *T) {
	f(w, r, logger, state)
}

// AdaptHandler adapts a Handler to http.Handler with explicitly supplied dependencies.
// The logger and state are shared across requests; use a project-local injector when
// request-scoped values need to be created for each request.
func AdaptHandler[T any](h Handler[T], logger *slog.Logger, state *T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTPWithRequestScope(w, r, logger, state)
	})
}
