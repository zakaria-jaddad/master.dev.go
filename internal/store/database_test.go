package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/zakaria-jaddad/master.dev.go/migrations"
)

// SetupTestDB gives each test its own schema, including migration history.
// TEST_DATABASE_URL can point to a disposable PostgreSQL instance.
func SetupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable"
	}
	admin, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { admin.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := admin.PingContext(ctx); err != nil {
		if os.Getenv("TEST_DATABASE_URL") == "" {
			t.Skipf("test PostgreSQL unavailable; start docker-compose.test.yaml or set TEST_DATABASE_URL: %v", err)
		}
		t.Fatal(err)
	}

	schema := fmt.Sprintf("workout_test_%d", time.Now().UnixNano())
	_, err = admin.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		if err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})

	config, err := url.Parse(dsn)
	require.NoError(t, err)
	params := config.Query()
	params.Set("search_path", schema)
	config.RawQuery = params.Encode()
	db, err := sql.Open("pgx", config.String())
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	require.NoError(t, MigrateFS(db, migrations.FS, "."))
	return db
}

func TestMigrate(t *testing.T) {
	db := SetupTestDB(t)
	tests := []struct {
		name string
		run  func() error
		fail bool
	}{
		{"embedded migrations are repeatable", func() error { return MigrateFS(db, migrations.FS, ".") }, false},
		{"filesystem migrations are repeatable", func() error { return Migrate(db, "../../migrations") }, false},
		{"missing migration directory", func() error { return MigrateFS(db, migrations.FS, "missing") }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()
			if tt.fail {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestOpen(t *testing.T) {
	db, err := Open()
	require.NoError(t, err)
	require.NoError(t, db.Close())
}

func TestStoreDatabaseFailures(t *testing.T) {
	db, err := sql.Open("pgx", "postgres://postgres@localhost/postgres?sslmode=disable")
	require.NoError(t, err)
	require.NoError(t, db.Close())
	workouts := NewPostgresWorkoutStore(db)
	users := NewPostgresUserStore(db)
	tokens := NewPostgresTokenStore(db)
	for _, tt := range []struct {
		name string
		run  func() error
	}{
		{"create workout", func() error { _, err := workouts.CreateWorkout(&Workout{}); return err }},
		{"get workout", func() error { _, err := workouts.GetWorkoutByID(1); return err }},
		{"list workouts", func() error { _, err := workouts.GetWorkouts(); return err }},
		{"update workout", func() error { return workouts.UpdateWorkout(&Workout{}) }},
		{"delete workout", func() error { return workouts.DeleteWorkout(1) }},
		{"get workout owner", func() error { _, err := workouts.GetWorkoutOwner(1); return err }},
		{"create user", func() error { _, err := users.CreateUser(&User{}); return err }},
		{"get user", func() error { _, err := users.GetUserByUsername("alice"); return err }},
		{"list users", func() error { _, err := users.GetUsers(); return err }},
		{"update user", func() error { return users.UpdateUser(&User{}) }},
		{"get user token", func() error { _, err := users.GetUserToken(ScopeAuth, "token"); return err }},
		{"create token", func() error { _, err := tokens.CreateNewToken(1, time.Hour, ScopeAuth); return err }},
		{"insert token", func() error { return tokens.Insert(&Token{}) }},
		{"delete tokens", func() error { return tokens.DeleteAllUserTokens(1, ScopeAuth) }},
		{"migrate", func() error { return MigrateFS(db, migrations.FS, ".") }},
	} {
		t.Run(tt.name, func(t *testing.T) { require.Error(t, tt.run()) })
	}
}
