package middleware

import "slices"

// Middleware wraps a handler with behavior that applies to a request.
type Middleware[H any] func(next H) H

// Chain applies middleware in the order provided: the first middleware is outermost.
func Chain[H any](mws ...Middleware[H]) Middleware[H] {
	return func(next H) H {
		for _, mw := range slices.Backward(mws) {
			next = mw(next)
		}
		return next
	}
}
