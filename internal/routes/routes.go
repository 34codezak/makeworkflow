/*
Maps URL paths and HTTP methods to handlers and attaches middleware.
	For example, POST /auth/login goes to the auth handler,
	and /tasks routes sit behind the auth middleware.
*/

package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/34codezak/makeworkflow/internal/config"
	"github.com/34codezak/makeworkflow/internal/handlers"
	"github.com/34codezak/makeworkflow/internal/middleware"
	"github.com/34codezak/makeworkflow/internal/services"
)

func Setup(authH *handlers.AuthHandler, taskH *handlers.TaskHandler, projectH *handlers.ProjectHandler, authSvc services.AuthService, cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	// Global middleware (chi)
	r.Use(chimw.RequestID)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Logger)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	}))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Public routes
	r.Post("/api/v1/auth/register", authH.Register)
	r.Post("/api/v1/auth/login", authH.Login)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(authSvc))

		// Projects
		r.Route("/api/v1/projects", func(r chi.Router) {
			r.Post("/", projectH.Create)
			r.Get("/", projectH.List)
			r.Get("/{id}", projectH.Get)
			r.Delete("/{id}", projectH.Delete)
		})

		// Tasks
		r.Route("/api/v1/tasks", func(r chi.Router) {
			r.Post("/", taskH.Create)
			r.Get("/{id}", taskH.Get)
			r.Patch("/{id}/status", taskH.UpdateStatus)
			r.Delete("/{id}", taskH.Delete)
		})

		r.Get("/api/v1/projects/{project_id}/tasks", taskH.List)
	})

	return r
}   



/*
Maps URL paths and HTTP methods to handlers and attaches middleware.
	For example, POST /auth/login goes to the auth handler,
	and /tasks routes sit behind the auth middleware.
*/

