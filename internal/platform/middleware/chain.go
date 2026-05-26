package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

// Chain aplica los middlewares de afuera hacia adentro.
// Chain(h, A, B, C) ejecuta: A → B → C → h
func Chain(h http.Handler, mm ...Middleware) http.Handler {
	for i := len(mm) - 1; i >= 0; i-- {
		h = mm[i](h)
	}
	return h
}
