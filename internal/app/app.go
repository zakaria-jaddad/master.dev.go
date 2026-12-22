package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/zakaria-jaddad/master.dev.go/internal/api"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
	"github.com/zakaria-jaddad/master.dev.go/migrations"
)

type App struct {
	Logger         *log.Logger
	WorkoutHandler *api.WorkoutHandler
	DB             *sql.DB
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

	// our stores will go here
	workoutStore := store.NewPostgresWorkoutStore(pgDB)

	// our handler will go here
	workoutHandler := api.NewWorkoutHandler(workoutStore, logger)

	app := App{
		Logger:         logger,
		WorkoutHandler: workoutHandler,
		DB:             pgDB,
	}

	return &app, nil
}

func (a *App) HealthCheck(w http.ResponseWriter, r *http.Request) {

	a.Logger.Println("accessed health check")
	fmt.Fprintf(w, "Status is available\n")
}
