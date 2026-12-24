package store

import (
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v4/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func SetupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("pgx", "postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// run migrations here if needed for out test db
	err = Migrate(db, "../../migrations/")
	if err != nil {
		t.Fatalf("migrations failed: %v", err)
	}

	_, err = db.Exec(`TRUNCATE users, workouts, workout_entries CASCADE`)
	if err != nil {
		t.Fatalf("truncating tables %v", err)
	}

	return db
}

// TODO: add more tests for other methods of the WorkoutStore interface

func TestCreateWorkout(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Close()

	workoutStore := NewPostgresWorkoutStore(db)

	// NOTE: this type of tests is called table-driven tests, and it's a common pattern in Go.
	// It allows you to define multiple test cases in a single test function.
	tests := []struct {
		name    string
		workout *Workout
		wantErr bool
	}{
		{
			name: "valid workout",
			workout: &Workout{
				Title:           "Morning Routine",
				Description:     "A quick morning workout",
				DurationMinutes: 30,
				CaloriesBurned:  200,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Bench press",
						Sets:         3,
						Reps:         intPtr(10),
						Weight:       floatPtr(135.5),
						Notes:        "warm up properly",
						OrderIndex:   1,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "workout with invlalid entries",
			workout: &Workout{
				Title:           "full body",
				Description:     "complete workout",
				DurationMinutes: 90,
				CaloriesBurned:  500,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Plank",
						Sets:         3,
						Reps:         intPtr(60),
						Notes:        "keep form",
						OrderIndex:   1,
					},
					{
						ExerciseName:    "squats",
						Sets:            4,
						Reps:            intPtr(12),
						DurationSeconds: intPtr(60),
						Weight:          floatPtr(185.0),
						Notes:           "full depth",
						OrderIndex:      2,
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createdWorkout, err := workoutStore.CreateWorkout(tt.workout)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.workout.Title, createdWorkout.Title)
			assert.Equal(t, tt.workout.Description, createdWorkout.Description)
			assert.Equal(t, tt.workout.DurationMinutes, createdWorkout.DurationMinutes)

			retrievedWorkout, err := workoutStore.GetWorkoutByID(createdWorkout.ID)
			require.NoError(t, err)

			assert.Equal(t, createdWorkout.ID, retrievedWorkout.ID)
			assert.Equal(t, len(createdWorkout.Entries), len(retrievedWorkout.Entries))

			for i := range retrievedWorkout.Entries {
				assert.Equal(t, createdWorkout.Entries[i].ExerciseName, retrievedWorkout.Entries[i].ExerciseName)
				assert.Equal(t, createdWorkout.Entries[i].Sets, retrievedWorkout.Entries[i].Sets)
				assert.Equal(t, createdWorkout.Entries[i].OrderIndex, retrievedWorkout.Entries[i].OrderIndex)
			}
		})
	}
}

func intPtr(n int) *int {
	return &n
}

func floatPtr(n float64) *float64 {
	return &n
}
