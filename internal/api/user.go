package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
	"github.com/zakaria-jaddad/master.dev.go/internal/utils"
)

type registerUserRequest struct {
	Username string `json:"username" validate:"required,min=3,max=30"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Bio      string `json:"bio" validate:"max=500"`
}

type UserHandler struct {
	UserStore store.UserStore
	logger    *log.Logger
	validator *validator.Validate
}

func (uh *UserHandler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req registerUserRequest

	// Get the request body and decode it into the struct
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		uh.logger.Println("failed to decode request body:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request body"})
		return
	}

	// Validate the request body
	if err := uh.validator.Struct(req); err != nil {
		uh.logger.Println("validation failed:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "validation failed", "details": err.Error()})
		return
	}

	user := store.User{
		Username: req.Username,
		Email:    req.Email,
		Bio:      req.Bio,
	}

	if err := user.Password.SetPassword(req.Password); err != nil {
		uh.logger.Println("failed to set password:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to create user"})
		return
	}

	// insert user into the database
	createdUser, err := uh.UserStore.CreateUser(&user)
	if err != nil {
		uh.logger.Println("failed to create user in store:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to create user"})
		return
	}
	_ = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"user": createdUser})
}

func NewUserHandler(userStore store.UserStore, logger *log.Logger, validator *validator.Validate) *UserHandler {
	return &UserHandler{
		UserStore: userStore,
		logger:    logger,
		validator: validator,
	}
}

func (uh *UserHandler) HandleGetUsers(w http.ResponseWriter, r *http.Request) {

	users, err := uh.UserStore.GetUsers()
	if err != nil {
		uh.logger.Println("failed to fetch users from store:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to fetch users"})
		return
	}
	_ = utils.WriteJSON(w, http.StatusOK, utils.Envelope{"users": users})
}

func (uh *UserHandler) HandleGetUserByUsername(w http.ResponseWriter, r *http.Request) {

	username := chi.URLParam(r, "username")
	if username == "" {
		uh.logger.Println("username parameter is missing")
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "username parameter is missing"})
		return
	}

	user, err := uh.UserStore.GetUserByUsername(username)
	if err != nil {
		uh.logger.Println("failed to fetch user")
		_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "failed to fetch the user"})
		return
	}
	if user == nil {
		_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "user not found"})
		return
	}

	_ = utils.WriteJSON(w, http.StatusOK, utils.Envelope{"user": user})
}

func (uh *UserHandler) HandleUpdateUser(w http.ResponseWriter, r *http.Request) {
	// username, err := utils.ReadUsernameParam(r)
	// if err != nil {
	// 	uh.logger.Println("failed to read username from request:", err)
	// 	_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid username"})
	// 	return
	// }

	// existingUser, err := uh.UserStore.GetUserByUsername(username)
	// if err != nil {
	// 	uh.logger.Println("failed to fetch user from store:", err)
	// 	_ = utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "user not found"})
	// 	return
	// }

	// var upateUserRequerst
}
