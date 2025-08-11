package httpx

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"go-study-01/internal/handlers"
	"go-study-01/internal/store"
)

type Deps struct {
	UsersRepo store.UserRepo
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()

	for _, mw := range commonMiddlewares() {
		r.Use(mw)
	}

	// health
	r.Get("/health", handlers.Health)

	// api
	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			uh := handlers.NewUsers(d.UsersRepo)
			r.Mount("/users", usersRoutes(uh))
		})
	})

	return r
}

func usersRoutes(h handlers.UserHandler) http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Route("/{id}", func(r chi.Router) {
		r.Get("/", h.Get)
		r.Put("/", h.Update)
		r.Delete("/", h.Delete)
	})
	return r
}
