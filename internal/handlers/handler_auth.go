package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	"uuid"
	"ysc-talenthub/internal/auth"
	"ysc-talenthub/internal/db"
	"ysc-talenthub/internal/response"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/alexedwards/argon2id"
)

func (app *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Error parsing JSON: %v", err))
		return
	}
	userId := pgtype.UUID{Bytes: uuid.New(), Valid: true}
	passwordHash, err := hashPassword(params.Password)
	if err != nil {
		response.RespondWithError(w, 500, fmt.Sprintf("Error hashing password: %v", err))
		return
	}
	
	err = app.DB.AddUserToDb(r.Context(), db.AddUserToDbParams{
		ID:           userId,
		Email:        params.Email,
		PasswordHash: passwordHash,
		Role:         db.UserRole(params.Role),
		Status:       db.StatusLevelPending,
		UpdatedAt:    pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	})

	if err != nil {
		response.RespondWithError(w, 500, fmt.Sprintf("Error Creating user: %v", err))
		return
	}

	if err := app.Sessions.RenewSession(r); err != nil {
		response.RespondWithError(w, 500, fmt.Sprintf("Error renewing session: %v", err))
		return
	}
	auth.GetSession(r).SetUserID(userId)

	response.RespondWithJSON(w, 201, map[string]interface{}{"message": "User created successfully"})
}

func (app *Handler) UserLogin(w http.ResponseWriter, r *http.Request) {

}

func hashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		log.Fatal("Failed to hash password: ", err)
	}
	return hash, nil
}

func checkPasswordHash(password, hash string) bool {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		log.Fatal("Failed to compare password and hash: ", err)
	}
	return match
}