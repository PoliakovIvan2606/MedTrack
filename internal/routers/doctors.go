package routers

import (
	"context"
	"encoding/json"
	"medods/internal/apperror"
	"medods/internal/models"
	"medods/pkg/logger"
	"net/http"

	"github.com/gorilla/mux"
)


type UseCaseDoctor interface{
	GetById(context.Context, int) (*models.Doctor, error)
	AddDoctor(context.Context, *models.DtoDoctor) (int, error)
	UpdateDoctor(context.Context, *models.DtoDoctor, int) (int, error)
	DeleteDoctor(context.Context, int) (int, error)
}

type RouterDoctor struct {
	mux *mux.Router
	uc UseCaseDoctor
}

func NewDoctor(mux *mux.Router, uc UseCaseDoctor) *RouterDoctor {
	return &RouterDoctor{
		mux: mux,
		uc: uc,
	}
}

func (r *RouterDoctor) Register() {
	r.mux.HandleFunc("/doctor/{id:[0-9]+}", apperror.Middleware(r.GetDoctors)).Methods("Get")
	r.mux.HandleFunc("/doctor/", apperror.Middleware(r.PostDoctors)).Methods("Post")
	r.mux.HandleFunc("/doctor/{id:[0-9]+}", apperror.Middleware(r.PutDoctors)).Methods("Put")
	r.mux.HandleFunc("/doctor/{id:[0-9]+}", apperror.Middleware(r.DeleteDoctors)).Methods("Delete")
}

// @Summary Get doctor by ID
// @Description Returns a single doctor by ID
// @Tags doctors
// @Accept json
// @Produce json
// @Param id path int true "Doctor ID"
// @Success 200 {object} models.Doctor
// @Failure 400 {object} apperror.AppError
// @Failure 404 {object} apperror.AppError
// @Router /doctor/{id} [get]
func (router *RouterDoctor) GetDoctors(w http.ResponseWriter, r *http.Request) error {
	id, err := parseFromPath(r, "id")
	if err != nil {
		return apperror.BadRequestError("failed to decode id")
	}

	doctor, err := router.uc.GetById(r.Context(), id)
	if err != nil {
		logger.Error(err)
		return apperror.ErrNotFound
	}

	if err := json.NewEncoder(w).Encode(map[string]models.Doctor{
		"doctor": *doctor,
	}); err != nil {
		return err
	}

	return nil
}

// @Summary Create doctor
// @Description Create a new doctor
// @Tags doctors
// @Accept json
// @Produce json
// @Param doctor body models.DtoDoctor true "Doctor data"
// @Success 201 {object} models.Doctor
// @Failure 400 {object} apperror.AppError
// @Failure 500 {object} apperror.AppError
// @Router /doctor/ [post]
func (router *RouterDoctor) PostDoctors(w http.ResponseWriter, r *http.Request) error {
	var dto models.DtoDoctor
    if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
        return apperror.BadRequestError("failed to decode data")
    }
	
	if errors := dto.Validate(); errors != nil {
		logger.Error(errors)
		return apperror.APIError("NS-000005", "not correct validate", errors)
	}

	id, err := router.uc.AddDoctor(r.Context(), &dto)
	if err != nil {
		logger.Error(err)
		return apperror.AlreadyExists("patient already exists")
	}

	if err := json.NewEncoder(w).Encode(map[string]int{
		"id": id,
	}); err != nil {
		return err
	}

	return nil
}

// @Summary Update doctor
// @Description Update doctor by ID
// @Tags doctors
// @Accept json
// @Produce json
// @Param id path int true "Doctor ID"
// @Param doctor body models.DtoDoctor true "Updated doctor data"
// @Success 200 {object} models.Doctor
// @Failure 400 {object} apperror.AppError
// @Failure 404 {object} apperror.AppError
// @Router /doctor/{id} [put]
func (router *RouterDoctor) PutDoctors(w http.ResponseWriter, r *http.Request) error {
	id, err := parseFromPath(r, "id")
	if err != nil {
		return apperror.BadRequestError("failed to decode id")
	}

	var dto models.DtoDoctor
    if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		logger.Error(err)
        return apperror.BadRequestError("failed to decode data")
    }
	
	if errors := dto.Validate(); errors != nil {
		logger.Error(errors)
		return apperror.APIError("NS-000005", "not correct validate", errors)
	}

	_, err = router.uc.UpdateDoctor(r.Context(), &dto, id)
	if err != nil {
		logger.Error(err)
		return apperror.ErrNotFound
	}
	
	if err := json.NewEncoder(w).Encode(map[string]int{
		"id": id,
	}); err != nil {
		return err
	}

	return nil
}

// @Summary Delete doctor
// @Description Delete doctor by ID
// @Tags doctors
// @Accept json
// @Produce json
// @Param id path int true "Doctor ID"
// @Success 204 "No Content"
// @Failure 400 {object} apperror.AppError
// @Failure 404 {object} apperror.AppError
// @Router /doctor/{id} [delete]
func (router *RouterDoctor) DeleteDoctors(w http.ResponseWriter, r *http.Request) error {
	id, err := parseFromPath(r, "id")
	if err != nil {
		logger.Error(err)
		return apperror.BadRequestError("failed to decode id")
	}

	_, err = router.uc.DeleteDoctor(r.Context(), id)
	if err != nil {
		logger.Error(err)
		return apperror.ErrNotFound
	}

	if err := json.NewEncoder(w).Encode(map[string]int{
		"id": id,
	}); err != nil {
		return err
	}

	return nil
}