package repository

import (
	"context"
	"errors"
	"fmt"
	"medods/internal/models"
	"medods/pkg/logger"
	"medods/pkg/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFoundDoctors = errors.New("not found doctor")
)

type Doctor struct {
	postgres.Client
}

func NewDoctor(psql postgres.Client) Doctor {
	return Doctor{psql}
}

func (r *Doctor) GetById(ctx context.Context, id int) (*models.Doctor, error) {
	const op = "repo.Doctors.GetById"

	sql := "SELECT * FROM doctors WHERE id = $1"

	var patient models.Doctor

	if err := r.QueryRow(ctx, sql, id).Scan(
		&patient.ID,
		&patient.FirstName,
		&patient.LastName,
		&patient.MiddleName,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.Doctor{}, fmt.Errorf("%s: %w", op, ErrNotFoundDoctors)
		}
		return &models.Doctor{}, fmt.Errorf("%s: failed to get doctor: %w", op, err)
	}

	logger.Infof("%s: get doctor id: %d, first_name: %s", op, id, patient.FirstName)
	return &patient, nil
}

func (r *Doctor) AddDoctor(ctx context.Context, p *models.DtoDoctor) (int, error) {
	const op = "repo.Doctors.AddDoctor"

    sql := `INSERT INTO doctors (first_name, last_name, middle_name) 
			VALUES ($1, $2, $3) RETURNING id`

    var id int
    if err := r.QueryRow(ctx, sql, p.FirstName, p.LastName, p.MiddleName).Scan(&id); err != nil {
        if pgxErr, ok := err.(*pgconn.PgError); ok && pgxErr.Code == "23505" {
            return 0, fmt.Errorf("%s: doctor with email %d already exists", op, id)
        }
        return 0, fmt.Errorf("%s: failed to add doctor: %w", op, err)
    }

    logger.Infof("%s: doctor add id: %d, first_name: %s", op, id, p.FirstName)
    return id, nil
}

func (r *Doctor) UpdateDoctor(ctx context.Context, p *models.DtoDoctor, id int) (int, error) {
	const op = "repo.Doctors.UpdatePatient"

	sql := `UPDATE doctors SET first_name = $1, last_name = $2, middle_name = $3 WHERE id = $4 RETURNING id;`

	if _, err := r.Exec(ctx, sql, p.FirstName, p.LastName, p.MiddleName, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w", op, ErrNotFoundDoctors)
		}
		return 0, fmt.Errorf("%s: failed to update doctor: %w", op, err)
	}
	
	logger.Infof("%s: update doctor id: %d", op, id)
	return id, nil
}


func (r *Doctor) DeleteDoctor(ctx context.Context, id int) (int, error) {
	const op = "repo.Doctors.DeletePatient"

	sql := `DELETE FROM doctors WHERE id = $1`

	if _, err := r.Exec(ctx, sql, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w", op, ErrNotFoundDoctors)
		}
		return 0, fmt.Errorf("%s: failed to delete patient: %w", op, err)
	}

	logger.Infof("%s: delete doctor id: %d", op, id)
	return id, nil
}