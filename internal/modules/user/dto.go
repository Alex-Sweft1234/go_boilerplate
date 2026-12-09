package user

import (
	"errors"
	"strings"

	"boilerplate/internal/platform/validator"
)

type CreateUserDTO struct {
	Name      string `json:"name" label:"Имя" validate:"required,max=100"`
	Email     string `json:"email" label:"Email" validate:"required,email,max=254"`
	Password  string `json:"password" label:"Пароль" validate:"required,min=8,maxbytes=72"`
	Recaptcha string `json:"recaptcha" label:"Капча" validate:"required"`
}

type UpdateUserDTO struct {
	Name     *string `json:"name" label:"Имя" validate:"omitempty,min=1,max=100"`
	Email    *string `json:"email" label:"Email" validate:"omitempty,email,max=254"`
	Password *string `json:"password" label:"Пароль" validate:"omitempty,min=8,maxbytes=72"`
}

func (d *CreateUserDTO) Validate() error {
	d.Name = strings.TrimSpace(d.Name)
	d.Email = normalizeEmail(d.Email)

	return validator.Struct(d)
}

func (d *UpdateUserDTO) Validate() error {
	if d.Name == nil && d.Email == nil && d.Password == nil {
		return errors.New("Необходимо указать хотя бы одно поле")
	}

	if d.Name != nil {
		*d.Name = strings.TrimSpace(*d.Name)
	}

	if d.Email != nil {
		*d.Email = normalizeEmail(*d.Email)
	}

	return validator.Struct(d)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
