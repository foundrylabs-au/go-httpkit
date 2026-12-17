package middleware

import (
	"reflect"
	"testing"
)

func TestChainMiddlewareOrder(t *testing.T) {
	var events []string
	wrap := func(name string) Middleware[func()] {
		return func(next func()) func() {
			return func() {
				events = append(events, name+" before")
				next()
				events = append(events, name+" after")
			}
		}
	}
	handler := func() {
		events = append(events, "handler")
	}

	Chain(wrap("first"), wrap("second"))(handler)()

	want := []string{"first before", "second before", "handler", "second after", "first after"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
}

func TestChainWithoutMiddlewarePreservesHandler(t *testing.T) {
	called := false
	handler := func() { called = true }

	Chain[func()]()(handler)()

	if !called {
		t.Fatal("handler was not called")
	}
}
