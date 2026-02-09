package handlers

import (
	"github.com/go-chi/chi/v5"
	chiMW "github.com/go-chi/chi/v5/middleware"
	"github.com/oseni99/goapi/internal/middleware"
)

func Handler(r *chi.Mux) {
	// using global middleware from chi
	r.Use(chiMW.StripSlashes)

	r.Route("/account", func(router chi.Router) {
		// my custom middleware
		router.Use(middleware.Authorization)

		router.Get("/coins", GetCoinBalance)
	})
}
