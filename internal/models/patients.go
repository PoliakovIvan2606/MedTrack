package models

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
)

type Patient struct {
	ID         int       `json:"id"`
	DtoPatient
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DtoPatient struct {
	FirstName  string    `json:"first_name" validate:"required,min=2,max=50"`
	LastName   string    `json:"last_name" validate:"required,min=2,max=50"`
	MiddleName string    `json:"middle_name" validate:"omitempty,max=50"`
	Birthday   Birthday  `json:"birthday" validate:"required"`
	Gender     string    `json:"gender" validate:"required,oneof=male female"`
	Height     int       `json:"height" validate:"required,gte=30,lte=250"`
	Weight     int       `json:"weight" validate:"required,gte=3,lte=300"`

	Doctors    []int     `json:"doctors" validate:"omitempty,dive,gt=0"`
}

func (p *DtoPatient) Validate() map[string]string {
	validate := validator.New()

	err := validate.Struct(p)
	if err == nil {
		return nil
	}

	errors := make(map[string]string)

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			switch fe.Tag() {
			case "required":
				errors[fe.Field()] = "обязательное поле"
			case "min":
				errors[fe.Field()] = fmt.Sprintf("длина/значение должно быть не меньше %s", fe.Param())
			case "max":
				errors[fe.Field()] = fmt.Sprintf("длина/значение должно быть не больше %s", fe.Param())
			case "gte":
				errors[fe.Field()] = fmt.Sprintf("значение должно быть ≥ %s", fe.Param())
			case "lte":
				errors[fe.Field()] = fmt.Sprintf("значение должно быть ≤ %s", fe.Param())
			case "oneof":
				errors[fe.Field()] = "значение должно быть одним из: male, female"
			default:
				errors[fe.Field()] = "некорректное значение"
			}
		}
	} else {
		errors["_error"] = err.Error()
	}

	return errors
}