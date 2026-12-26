package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/zakaria-jaddad/master.dev.go/internal/api"
	"github.com/zakaria-jaddad/master.dev.go/internal/middleware"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
	"github.com/zakaria-jaddad/master.dev.go/migrations"
)

type App struct {
	Logger         *log.Logger
	WorkoutHandler *api.WorkoutHandler
	UserHandler    *api.UserHandler
	TokenHandler   *api.TokenHandler
	DB             *sql.DB
	Middleware     middleware.UserMiddleware
	validator      *validator.Validate
}

func NewApp() (*App, error) {
	pgDB, err := store.Open()
	if err != nil {
		return nil, err
	}

	err = store.MigrateFS(pgDB, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	validator := validator.New()

	// our stores will go here
	workoutStore := store.NewPostgresWorkoutStore(pgDB)
	userStore := store.NewPostgresUserStore(pgDB)
	tokeStore := store.NewPostgresTokenStore(pgDB)

	// our handler will go here
	workoutHandler := api.NewWorkoutHandler(workoutStore, logger) // TODO: Add validator
	userHandler := api.NewUserHandler(userStore, logger, validator)
	tokenHandler := api.NewTokenHandler(tokeStore, userStore, logger, validator)
	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}

	app := App{
		Logger:         logger,
		UserHandler:    userHandler,
		WorkoutHandler: workoutHandler,
		TokenHandler:   tokenHandler,
		Middleware:     middlewareHandler,
		DB:             pgDB,
	}

	return &app, nil
}

func (a *App) HealthCheck(w http.ResponseWriter, r *http.Request) {

	a.Logger.Println("accessed health check")
	fmt.Fprintf(w, "Status is available\n")
}
