package usecase

import (
	"context"
	"medods/internal/models"
	"medods/internal/repository"
)


type DoctorRepository interface {
	GetById(context.Context, int) (*models.Doctor, error)
	AddDoctor(context.Context, *models.DtoDoctor) (int, error)
	UpdateDoctor(context.Context, *models.DtoDoctor, int) (int, error)
	DeleteDoctor(context.Context, int) (int, error)
}

type Doctor struct {
	repo repository.Doctor
}

// Maby оборачивать ошибки

func NewDoctor(repo repository.Doctor) Doctor {
	return Doctor{repo: repo}
}

func (uc *Doctor) GetById(ctx context.Context, id int) (*models.Doctor, error) {
	return uc.repo.GetById(ctx, id)
}

func (uc *Doctor) AddDoctor(ctx context.Context, doctor *models.DtoDoctor) (int, error) {
	return uc.repo.AddDoctor(ctx, doctor)
}

func (uc *Doctor) UpdateDoctor(ctx context.Context, patient *models.DtoDoctor, id int) (int, error) {
	return uc.repo.UpdateDoctor(ctx, patient, id)
}

func (uc *Doctor) DeleteDoctor(ctx context.Context, id int) (int, error) {
	return uc.repo.DeleteDoctor(ctx, id)
}