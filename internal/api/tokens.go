package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/zakaria-jaddad/master.dev.go/internal/store"
	"github.com/zakaria-jaddad/master.dev.go/internal/utils"
)

type TokenHandler struct {
	tokenStore store.TokenStore
	userStore  store.UserStore
	logger     *log.Logger
	validator  *validator.Validate
}

func NewTokenHandler(tokenStore store.TokenStore, userStore store.UserStore, logger *log.Logger, validator *validator.Validate) *TokenHandler {

	return &TokenHandler{
		tokenStore: tokenStore,
		userStore:  userStore,
		logger:     logger,
		validator:  validator,
	}
}

type createTokenRequest struct {
	Username string `json:"username" validate:"required,min=3,max=30"`
	Password string `json:"password" validate:"required,min=6"`
}

func (th *TokenHandler) HandleCreateToken(w http.ResponseWriter, r *http.Request) {
	var req createTokenRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		th.logger.Println("failed to decode request body:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request body"})
		return
	}

	// Validate the request body
	if err := th.validator.Struct(req); err != nil {
		th.logger.Println("validation failed:", err)
		_ = utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "validation failed", "details": err.Error()})
		return
	}

	// Get the user by user username
	user, err := th.userStore.GetUserByUsername(req.Username)
	if err != nil {
		th.logger.Println("failed to get user by username:", err)
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "invalid username or password"})
		return
	}

	if user == nil {
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "invalid username or password"})
		return
	}

	// Validate the password
	passwordDoMatch, err := user.Password.ComparePassword(req.Password)
	if err != nil || !passwordDoMatch {
		th.logger.Println("failed to compare password:", err)
		_ = utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "invalid username or password"})
		return
	}

	token, err := th.tokenStore.CreateNewToken(user.ID, 24*time.Hour, store.ScopeAuth)
	if err != nil {
		th.logger.Println("failed to create new token:", err)
		_ = utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to create token"})
		return
	}

	_ = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"token": token})
}
