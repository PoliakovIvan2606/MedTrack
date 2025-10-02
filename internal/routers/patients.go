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


type UseCasePatients interface{
	GetById(context.Context, int) (*models.Patient, error)
	AddPatient(context.Context, *models.DtoPatient) (int, error)
	UpdatePatient(context.Context, *models.DtoPatient, int) (int, error)
	DeletePatient(context.Context, int) (int, error)
}

type RouterPatient struct {
	mux *mux.Router
	uc UseCasePatients
}

func NewPatient(mux *mux.Router, uc UseCasePatients) *RouterPatient {
	return &RouterPatient{
		mux: mux,
		uc: uc,
	}
}

func (r *RouterPatient) Register() {
	r.mux.HandleFunc("/patient/{id:[0-9]+}", apperror.Middleware(r.GetPatients)).Methods("Get")
	r.mux.HandleFunc("/patient/", apperror.Middleware(r.PostPatients)).Methods("Post")
	r.mux.HandleFunc("/patient/{id:[0-9]+}", apperror.Middleware(r.PutPatients)).Methods("Put")
	r.mux.HandleFunc("/patient/{id:[0-9]+}", apperror.Middleware(r.DeletePatients)).Methods("Delete")
}

// @Summary Get patient by ID
// @Description Returns a single patient by ID
// @Tags patients
// @Accept json
// @Produce json
// @Param id path int true "Patient ID"
// @Success 200 {object} models.Patient
// @Failure 404 {object} apperror.AppError
// @Router /patient/{id} [get]
func (router *RouterPatient) GetPatients(w http.ResponseWriter, r *http.Request) error {
	id, err := parseFromPath(r, "id")
	if err != nil {
		logger.Error(err)
		return apperror.BadRequestError("failed to decode id")
	}

	patient, err := router.uc.GetById(r.Context(), id)
	if err != nil {
		logger.Error(err)
		return apperror.ErrNotFound
	}

	if err := json.NewEncoder(w).Encode(map[string]models.Patient{
		"patient": *patient,
	}); err != nil {
		return err
	}

	return nil
}

// @Summary Create patient
// @Description Create a new patient
// @Tags patients
// @Accept json
// @Produce json
// @Param patient body models.DtoPatient true "Patient data"
// @Success 201 {object} models.Patient
// @Failure 400 {object} apperror.AppError
// @Router /patient/ [post]
func (router *RouterPatient) PostPatients(w http.ResponseWriter, r *http.Request) error {
	var dto models.DtoPatient
    if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		logger.Error(err)
        return apperror.BadRequestError("failed to decode data")
    }
	
	if errors := dto.Validate(); errors != nil {
		logger.Error(errors)
		return apperror.APIError("NS-000005", "not correct validate", errors)
	}

	id, err := router.uc.AddPatient(r.Context(), &dto)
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

// @Summary Update patient
// @Description Update patient by ID
// @Tags patients
// @Accept json
// @Produce json
// @Param id path int true "Patient ID"
// @Param patient body models.DtoPatient true "Updated patient data"
// @Success 200 {object} models.Patient
// @Failure 400 {object} apperror.AppError
// @Failure 404 {object} apperror.AppError
// @Router /patient/{id} [put]
func (router *RouterPatient) PutPatients(w http.ResponseWriter, r *http.Request) error {
	id, err := parseFromPath(r, "id")
	if err != nil {
		logger.Error(err)
		return apperror.BadRequestError("failed to decode id")
	}

	var dto models.DtoPatient
    if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		logger.Error(err)
        return apperror.BadRequestError("failed to decode data")
    }
	
	if errors := dto.Validate(); errors != nil {
		logger.Error(errors)
		return apperror.APIError("NS-000005", "not correct validate", errors)
	}

	_, err = router.uc.UpdatePatient(r.Context(), &dto, id)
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

// @Summary Delete patient
// @Description Delete patient by ID
// @Tags patients
// @Accept json
// @Produce json
// @Param id path int true "Patient ID"
// @Success 204 "No Content"
// @Failure 404 {object} apperror.AppError
// @Router /patient/{id} [delete]
func (router *RouterPatient) DeletePatients(w http.ResponseWriter, r *http.Request) error {
	id, err := parseFromPath(r, "id")
	if err != nil {
		logger.Error(err)
		return apperror.BadRequestError("failed to decode id")
	}

	_, err = router.uc.DeletePatient(r.Context(), id)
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