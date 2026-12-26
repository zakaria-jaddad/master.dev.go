package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/zakaria-jaddad/master.dev.go/internal/app"
)

func SetupRoutes(app *app.App) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", app.HealthCheck)

	r.Group(func(r chi.Router) {
		r.Use(app.Middleware.Authenticate)

		r.Get("/workouts/{id}", app.WorkoutHandler.HandleGetWorkoutByID)
		r.Get("/workouts", app.WorkoutHandler.HandleGetWokouts)
		r.Post("/workouts", app.Middleware.RequireAuthenticatedUser(app.WorkoutHandler.HandleCreateWorkout))
		r.Put("/workouts/{id}", app.Middleware.RequireAuthenticatedUser(app.WorkoutHandler.HandleUpdateWorkout))
		r.Delete("/workouts/{id}", app.Middleware.RequireAuthenticatedUser(app.WorkoutHandler.HandleDeleteWorkout))
	})

	// User routes
	r.Post("/users", app.UserHandler.HandleRegisterUser)
	r.Post("/tokens/authentication", app.TokenHandler.HandleCreateToken)
	return r
}
