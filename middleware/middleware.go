package middleware

import (
	"net/http"
	"slices"
)

type Middleware func(next http.Handler) http.Handler

func Wrap(mws ...Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		for _, mw := range slices.Backward(mws) {
			next = mw(next)
		}
		return next
	}
}
