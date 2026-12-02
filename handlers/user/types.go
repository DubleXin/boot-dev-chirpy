package user

import (
	"time"

	"github.com/google/uuid"
)

type userRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	Id          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdateddAt  time.Time `json:"updated_at"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
	Email       string    `json:"email"`
}
