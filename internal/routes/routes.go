package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/zakaria-jaddad/master.dev.go/internal/app"
)

func SetupRoutes(app *app.App) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", app.HealthCheck)
	r.Get("/workouts/{id}", app.WorkoutHandler.HandleGetWorkoutByID)
	r.Get("/workouts", app.WorkoutHandler.HandleGetWokouts)

	r.Post("/workouts", app.WorkoutHandler.HandleCreateWorkout)
	r.Put("/workouts/{id}", app.WorkoutHandler.HandleUpdateWorkout)
	return r
}
