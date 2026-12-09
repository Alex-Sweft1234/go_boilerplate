package auth

import (
	"strings"
	"time"

	"boilerplate/internal/platform/validator"
)

type LoginDTO struct {
	Email    string `json:"email" label:"Email" validate:"required,max=254"`
	Password string `json:"password" label:"Пароль" validate:"required,maxbytes=72"`
}

type TokenResponse struct {
	AccessToken string    `json:"accessToken"`
	TokenType   string    `json:"tokenType"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

func (d *LoginDTO) Validate() error {
	d.Email = strings.ToLower(strings.TrimSpace(d.Email))

	return validator.Struct(d)
}
