package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/zakaria-jaddad/master.dev.go/internal/middleware"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
	"github.com/zakaria-jaddad/master.dev.go/internal/utils"
)

type WorkoutHandler struct {
	WorkoutStore store.WorkoutStore
	logger       *log.Logger
}

func NewWorkoutHandler(workoutStore store.WorkoutStore, logger *log.Logger) *WorkoutHandler {
	return &WorkoutHandler{
		WorkoutStore: workoutStore,
		logger:       logger,
	}
}

func (wh *WorkoutHandler) HandleGetWokouts(w http.ResponseWriter, r *http.Request) {

	workouts, err := wh.WorkoutStore.GetWorkouts()
	if err != nil {
		wh.logger.Println("failed to fetch workouts from store:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to fetch workouts"})
		return
	}
	_ = utils.WriteJSON(w, http.StatusOK, utils.Envelope{"workouts": workouts})
}

func (wh *WorkoutHandler) HandleGetWorkoutByID(w http.ResponseWriter, r *http.Request) {

	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Println("failed to read workout ID from request:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid workout ID"})
		return
	}

	workout, err := wh.WorkoutStore.GetWorkoutByID(workoutID)
	if err != nil {
		wh.logger.Println("failed to fetch workout from store:", err)
		_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "failed to fetch the workout"})
		return
	}
	if workout == nil {
		_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
		return
	}

	_ = utils.WriteJSON(w, http.StatusOK, utils.Envelope{"workout": workout})
}

func (wh *WorkoutHandler) HandleCreateWorkout(w http.ResponseWriter, r *http.Request) {
	var workout store.Workout
	err := json.NewDecoder(r.Body).Decode(&workout)
	if err != nil {
		wh.logger.Println("failed to decode workout from request body:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request body"})
		return
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser == store.AnonymousUser {
		wh.logger.Println("unauthorized attempt to create workout")
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "unauthorized"})
		return
	}

	workout.UserID = currentUser.ID

	createdWorkout, err := wh.WorkoutStore.CreateWorkout(&workout)
	if err != nil {
		wh.logger.Println("failed to create workout in store:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to create workout"})
		return
	}
	_ = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"workout": createdWorkout})
}

func (wh *WorkoutHandler) HandleUpdateWorkout(w http.ResponseWriter, r *http.Request) {

	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Println("failed to read workout ID from request:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid workout ID"})
		return
	}

	existingWorkout, err := wh.WorkoutStore.GetWorkoutByID(int(workoutID))
	if err != nil {
		wh.logger.Println("failed to fetch workout from store:", err)
		_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "failed to fetch the workout"})
		return
	}
	if existingWorkout == nil {
		_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
		return
	}

	var updateWorkoutRequest struct {
		Title           *string              `json:"title"`
		Description     *string              `json:"description"`
		DurationMinutes *int                 `json:"duration_minutes"`
		CaloriesBurned  *int                 `json:"calories_burned"`
		Entries         []store.WorkoutEntry `json:"entries"`
	}

	err = json.NewDecoder(r.Body).Decode(&updateWorkoutRequest)
	if err != nil {
		wh.logger.Println("failed to decode update workout request:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request body"})
		return
	}

	if updateWorkoutRequest.Title != nil {
		existingWorkout.Title = *updateWorkoutRequest.Title
	}
	if updateWorkoutRequest.Description != nil {
		existingWorkout.Description = *updateWorkoutRequest.Description
	}
	if updateWorkoutRequest.DurationMinutes != nil {
		existingWorkout.DurationMinutes = *updateWorkoutRequest.DurationMinutes
	}
	if updateWorkoutRequest.CaloriesBurned != nil {
		existingWorkout.CaloriesBurned = *updateWorkoutRequest.CaloriesBurned
	}
	if updateWorkoutRequest.Entries != nil {
		existingWorkout.Entries = updateWorkoutRequest.Entries
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser == store.AnonymousUser || existingWorkout.UserID != currentUser.ID {
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "unauthorized"})
		return
	}

	workoutOwnerID, err := wh.WorkoutStore.GetWorkoutOwner(int(workoutID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
			return
		}
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to fetch workout owner"})
		return
	}

	if workoutOwnerID != currentUser.ID {
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "unauthorized"})
		return
	}

	err = wh.WorkoutStore.UpdateWorkout(existingWorkout)
	if err != nil {
		wh.logger.Println("failed to update workout in store:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to update workout"})
		return
	}
	_ = utils.WriteJSON(w, http.StatusOK, utils.Envelope{"workout": existingWorkout})
}

func (wh *WorkoutHandler) HandleDeleteWorkout(w http.ResponseWriter, r *http.Request) {
	// Get the workout ID from the URL parameters
	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Println("failed to read workout ID from request:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid workout ID"})
		return
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser == store.AnonymousUser {
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "unauthorized"})
		return
	}

	workoutOwnerID, err := wh.WorkoutStore.GetWorkoutOwner(workoutID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
			return
		}
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to fetch workout owner"})
		return
	}

	if workoutOwnerID != currentUser.ID {
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "unauthorized"})
		return
	}

	if err := wh.WorkoutStore.DeleteWorkout(int(workoutID)); err != nil {
		wh.logger.Println("failed to delete workout from store:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to delete workout"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
