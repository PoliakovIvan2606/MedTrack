package usecase

import (
	"context"
	"medods/internal/models"
	"medods/internal/repository"
)


type PatientRepository interface {
	GetById(context.Context, int) (*models.Patient, error)
	AddPatient(context.Context, *models.DtoPatient) (int, error)
	UpdatePatient(context.Context, *models.DtoPatient, int) (int, error)
	DeletePatient(context.Context, int) (int, error)
}

type Patient struct {
	repo repository.Patient
}

func NewPatient(repo repository.Patient) Patient {
	return Patient{repo: repo}
}

func (uc *Patient) GetById(ctx context.Context, id int) (*models.Patient, error) {
	return uc.repo.GetById(ctx, id)
}

func (uc *Patient) AddPatient(ctx context.Context, patient *models.DtoPatient) (int, error) {
	return uc.repo.AddPatient(ctx, patient)
}

func (uc *Patient) UpdatePatient(ctx context.Context, patient *models.DtoPatient, id int) (int, error) {
	return uc.repo.UpdatePatient(ctx, patient, id)
}

func (uc *Patient) DeletePatient(ctx context.Context, id int) (int, error) {
	return uc.repo.DeletePatient(ctx, id)
}