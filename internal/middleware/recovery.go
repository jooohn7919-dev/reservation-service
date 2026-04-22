package middleware

import (
	"log"
	"net/http"
	"reservation-service/internal/response"
)

func Recovery(next http.Handler) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		defer func() {
			if rec := recover(); rec != nil {
				log.Printf(
					"panic recovered: %v",
					rec,
				)

				response.Error(
					w, http.StatusInternalServerError,
					"INTERNAL ERROR",
					"something went wrong",
				)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
