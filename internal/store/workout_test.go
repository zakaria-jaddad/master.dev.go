package store

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func intPtr(n int) *int           { return &n }
func floatPtr(n float64) *float64 { return &n }

func seedUser(t *testing.T, db *sql.DB, username string) *User {
	t.Helper()
	user := &User{Username: username, Email: username + "@example.com", Bio: "Bio"}
	// A valid hash is only needed by password/authentication tests.
	user.Password.hash = []byte("fixture")
	created, err := NewPostgresUserStore(db).CreateUser(user)
	require.NoError(t, err)
	return created
}

func sampleWorkout(userID int) *Workout {
	return &Workout{UserID: userID, Title: "Strength", Description: "Morning", DurationMinutes: 30, CaloriesBurned: 200,
		Entries: []WorkoutEntry{
			{ExerciseName: "Squat", Sets: 3, Reps: intPtr(10), Weight: floatPtr(50), Notes: "Warm up", OrderIndex: 2},
			{ExerciseName: "Plank", Sets: 2, DurationSeconds: intPtr(30), OrderIndex: 1},
		},
	}
}

func seedWorkout(t *testing.T, db *sql.DB, userID int) *Workout {
	t.Helper()
	workout, err := NewPostgresWorkoutStore(db).CreateWorkout(sampleWorkout(userID))
	require.NoError(t, err)
	return workout
}

func TestCreateWorkout(t *testing.T) {
	db := SetupTestDB(t)
	user := seedUser(t, db, "athlete")
	workouts := NewPostgresWorkoutStore(db)
	tests := []struct {
		name    string
		change  func(*Workout)
		wantErr bool
	}{
		{"reps and timed entries", func(w *Workout) {}, false},
		{"no entries", func(w *Workout) { w.Entries = nil }, false},
		{"both reps and duration", func(w *Workout) { w.Entries[1].Reps = intPtr(10) }, true},
		{"neither reps nor duration", func(w *Workout) { w.Entries[1].DurationSeconds = nil }, true},
		{"unknown owner", func(w *Workout) { w.UserID = -1 }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, err := workouts.GetWorkouts()
			require.NoError(t, err)
			input := sampleWorkout(user.ID)
			tt.change(input)
			created, err := workouts.CreateWorkout(input)
			if tt.wantErr {
				require.Error(t, err)
				after, err := workouts.GetWorkouts()
				require.NoError(t, err)
				require.Len(t, after, len(before), "failed insert must roll back")
				return
			}
			require.NoError(t, err)
			require.Positive(t, created.ID)
			got, err := workouts.GetWorkoutByID(created.ID)
			require.NoError(t, err)
			require.Equal(t, input.UserID, got.UserID)
			require.Equal(t, input.Title, got.Title)
			require.Equal(t, input.Description, got.Description)
			require.Equal(t, input.DurationMinutes, got.DurationMinutes)
			require.Equal(t, input.CaloriesBurned, got.CaloriesBurned)
			require.ElementsMatch(t, input.Entries, got.Entries)
			if len(got.Entries) > 1 {
				require.Less(t, got.Entries[0].OrderIndex, got.Entries[1].OrderIndex)
			}
		})
	}
}

func TestWorkoutReads(t *testing.T) {
	db := SetupTestDB(t)
	user := seedUser(t, db, "reader")
	workouts := NewPostgresWorkoutStore(db)
	first := seedWorkout(t, db, user.ID)
	second := seedWorkout(t, db, user.ID)
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"find existing", func(t *testing.T) {
			got, err := workouts.GetWorkoutByID(first.ID)
			require.NoError(t, err)
			require.Equal(t, first.ID, got.ID)
			require.ElementsMatch(t, first.Entries, got.Entries)
		}},
		{"find missing", func(t *testing.T) {
			got, err := workouts.GetWorkoutByID(-1)
			require.NoError(t, err)
			require.Nil(t, got)
		}},
		{"list all", func(t *testing.T) {
			got, err := workouts.GetWorkouts()
			require.NoError(t, err)
			require.Len(t, got, 2)
			require.ElementsMatch(t, []int{first.ID, second.ID}, []int{got[0].ID, got[1].ID})
			for _, workout := range got {
				require.Equal(t, user.ID, workout.UserID)
				require.Len(t, workout.Entries, 2)
			}
		}},
		{"owner exists", func(t *testing.T) {
			id, err := workouts.GetWorkoutOwner(first.ID)
			require.NoError(t, err)
			require.Equal(t, user.ID, id)
		}},
		{"owner missing", func(t *testing.T) {
			_, err := workouts.GetWorkoutOwner(-1)
			require.ErrorIs(t, err, sql.ErrNoRows)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestUpdateWorkout(t *testing.T) {
	db := SetupTestDB(t)
	user := seedUser(t, db, "editor")
	workouts := NewPostgresWorkoutStore(db)
	tests := []struct {
		name    string
		change  func(*Workout)
		wantErr error
		invalid bool
	}{
		{"replace entries and details", func(w *Workout) {
			w.Title = "Cardio"
			w.Description = "Evening"
			w.DurationMinutes = 45
			w.CaloriesBurned = 300
			w.Entries = []WorkoutEntry{{ExerciseName: "Run", Sets: 1, DurationSeconds: intPtr(60), OrderIndex: 1}}
		}, nil, false},
		{"remove all entries", func(w *Workout) { w.Entries = nil }, nil, false},
		{"missing workout", func(w *Workout) { w.ID = -1 }, sql.ErrNoRows, false},
		{"invalid entry rolls back", func(w *Workout) { w.Title = "Changed"; w.Entries[0].Reps = intPtr(1) }, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := seedWorkout(t, db, user.ID)
			changed, err := workouts.GetWorkoutByID(original.ID)
			require.NoError(t, err)
			tt.change(changed)
			err = workouts.UpdateWorkout(changed)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			if tt.invalid {
				require.Error(t, err)
				got, err := workouts.GetWorkoutByID(original.ID)
				require.NoError(t, err)
				require.Equal(t, original.Title, got.Title)
				require.ElementsMatch(t, original.Entries, got.Entries)
				return
			}
			require.NoError(t, err)
			got, err := workouts.GetWorkoutByID(original.ID)
			require.NoError(t, err)
			require.Equal(t, changed.Title, got.Title)
			require.Equal(t, changed.Description, got.Description)
			require.Equal(t, changed.DurationMinutes, got.DurationMinutes)
			require.Equal(t, changed.CaloriesBurned, got.CaloriesBurned)
			require.Len(t, got.Entries, len(changed.Entries))
			for i := range got.Entries {
				want := changed.Entries[i]
				want.ID = got.Entries[i].ID
				require.Equal(t, want, got.Entries[i])
			}
		})
	}
}

func TestDeleteWorkout(t *testing.T) {
	db := SetupTestDB(t)
	user := seedUser(t, db, "deleter")
	workouts := NewPostgresWorkoutStore(db)
	for _, tt := range []struct {
		name    string
		missing bool
		repeat  bool
		wantErr error
	}{
		{"delete existing and cascade entries", false, false, nil},
		{"delete missing", true, false, sql.ErrNoRows},
		{"delete already removed", false, true, sql.ErrNoRows},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id := -1
			if !tt.missing {
				id = seedWorkout(t, db, user.ID).ID
			}
			if tt.repeat {
				require.NoError(t, workouts.DeleteWorkout(id))
			}
			err := workouts.DeleteWorkout(id)
			require.ErrorIs(t, err, tt.wantErr)
			got, err := workouts.GetWorkoutByID(id)
			require.NoError(t, err)
			require.Nil(t, got)
			var count int
			require.NoError(t, db.QueryRow("SELECT count(*) FROM workout_entries WHERE workout_id = $1", id).Scan(&count))
			require.Zero(t, count)
		})
	}
}
