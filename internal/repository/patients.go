package repository

import (
	"context"
	"errors"
	"fmt"
	"medods/internal/models"
	"medods/pkg/logger"
	"medods/pkg/postgres"
	"time"

	"github.com/jackc/pgx/v5"
	// "github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFoundPatient = errors.New("not found patient")
)

type Patient struct {
	postgres.Client
}

func NewPatient(psql postgres.Client) Patient {
	return Patient{psql}
}

func (r *Patient) GetById(ctx context.Context, id int) (*models.Patient, error) {
	const op = "repo.Patient.GetById"

	sql := "SELECT * FROM patients WHERE id = $1"

	var patient models.Patient

	if err := r.QueryRow(ctx, sql, id).Scan(
		&patient.ID,
		&patient.FirstName,
		&patient.LastName,
		&patient.MiddleName,
		&patient.Birthday,
		&patient.Gender,
		&patient.Height,
		&patient.Weight,
		&patient.CreatedAt,
		&patient.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.Patient{}, fmt.Errorf("%s: %w", op, ErrNotFoundPatient)
		}
		return &models.Patient{}, fmt.Errorf("%s: failed to get patient: %w", op, err)
	}

	logger.Infof("%s: Get patient id: %d, first_name: %s", op, id, patient.FirstName)
	return &patient, nil
}
/*
func (r *Patient) AddPatient(ctx context.Context, p *models.DtoPatient) (int, error) {
	const op = "repo.Patient.AddPatient"

    sql := `INSERT INTO patients (first_name, last_name, middle_name, 
			birthday, gender, height, weight) 
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`

    var id int
    if err := r.QueryRow(ctx, sql, p.FirstName, p.LastName, p.MiddleName, p.Birthday,
	p.Gender, p.Height, p.Weight).Scan(&id); err != nil {
        if pgxErr, ok := err.(*pgconn.PgError); ok && pgxErr.Code == "23505" {
            return 0, fmt.Errorf("%s: patient with id %d already exists", op, id)
        }
        return 0, fmt.Errorf("%s: failed to add patient: %w", op, err)
    }

    logger.Infof("%s: Patient add id: %d, first_name: %s", op, id, p.FirstName)
    return id, nil
}
*/


func (r *Patient) AddPatient(ctx context.Context, dto *models.DtoPatient) (int, error) {
	tx, err := r.Begin(ctx)
    if err != nil {
        return 0, fmt.Errorf("failed to begin transaction: %w", err)
    }
    defer tx.Rollback(ctx)

    var patientID int
    err = tx.QueryRow(ctx, `
        INSERT INTO patients (first_name, last_name, middle_name, birthday, gender, height, weight)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `,
        dto.FirstName,
        dto.LastName,
        dto.MiddleName,
        dto.Birthday,
        dto.Gender,
        dto.Height,
        dto.Weight,
    ).Scan(&patientID)
    if err != nil {
        return 0, fmt.Errorf("failed to insert patient: %w", err)
    }

    // Если переданы доктора → вставляем связи
    for _, doctorID := range dto.Doctors {
        _, err := tx.Exec(ctx, `
            INSERT INTO doctor_patients (doctor_id, patient_id)
            VALUES ($1, $2)
        `, doctorID, patientID)
        if err != nil {
            return 0, fmt.Errorf("failed to link doctor %d with patient %d: %w", doctorID, patientID, err)
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return 0, fmt.Errorf("failed to commit transaction: %w", err)
    }

    return patientID, nil
}




/*
func (r *Patient) UpdatePatient(ctx context.Context, p *models.DtoPatient, id int) (int, error) {
	const op = "repo.Patient.UpdatePatient"

	sql := `UPDATE patients SET first_name = $1, last_name = $2, middle_name = $3, birthday = $4, 
	gender = $5, height = $6, weight = $7, updated_at = now() WHERE id = $8 RETURNING id;`

	if _, err := r.Exec(ctx, sql, p.FirstName, p.LastName, p.MiddleName, p.Birthday,
	p.Gender, p.Height, p.Weight, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w", op, ErrNotFoundPatient)
		}
		return 0, fmt.Errorf("%s: failed to update patient: %w", op, err)
	}
	
	logger.Infof("%s: update patient id: %d", op, id)
	return id, nil
}
*/

// пример метода в usecase (r.db — *pgxpool.Pool)
func (r *Patient) UpdatePatient(ctx context.Context, dto *models.DtoPatient, id int) (int, error) {
    tx, err := r.Begin(ctx)
    if err != nil {
        return 0, fmt.Errorf("begin tx: %w", err)
    }
    defer tx.Rollback(ctx)

    // 1) Обновляем поля пациента
    cmd, err := tx.Exec(ctx, `
        UPDATE patients
        SET first_name=$1, last_name=$2, middle_name=$3,
            birthday=$4, gender=$5, height=$6, weight=$7, updated_at=NOW()
        WHERE id=$8
    `,
        dto.FirstName, dto.LastName, dto.MiddleName,
        time.Time(dto.Birthday), // если Birthday тип кастомный
        dto.Gender, dto.Height, dto.Weight, id,
    )
    if err != nil {
        return 0, fmt.Errorf("update patient: %w", err) // тут можно парсить pgErr
    }
    if cmd.RowsAffected() == 0 {
        return 0, fmt.Errorf("patient %d not found", id)
    }

    // 2) Если пришёл список doctors — синхронизируем связи
    if dto.Doctors != nil { // nil = не трогать, [] = удалить все
        // Опционально: проверить, что все doctor ids вообще существуют (рекомендуется)
        if len(dto.Doctors) > 0 {
            var cnt int
            err = tx.QueryRow(ctx, `SELECT count(*) FROM doctors WHERE id = ANY($1)`, dto.Doctors).Scan(&cnt)
            if err != nil {
                return 0, fmt.Errorf("check doctors exist: %w", err)
            }
            if cnt != len(dto.Doctors) {
                return 0, fmt.Errorf("one or more doctor ids not found")
            }
        }

        // Получаем текущие doctor_id для пациента
        rows, err := tx.Query(ctx, `SELECT doctor_id FROM doctor_patients WHERE patient_id = $1`, id)
        if err != nil {
            return 0, fmt.Errorf("select doctor links: %w", err)
        }
        existingMap := make(map[int]struct{})
        for rows.Next() {
            var did int
            if err := rows.Scan(&did); err != nil {
                rows.Close()
                return 0, fmt.Errorf("scan doctor links: %w", err)
            }
            existingMap[did] = struct{}{}
        }
        rows.Close()

        // desiredMap
        desiredMap := make(map[int]struct{})
        for _, d := range dto.Doctors {
            desiredMap[d] = struct{}{}
        }

        // вычисляем toInsert и toDelete
        var toInsert []int
        var toDelete []int

        for d := range desiredMap {
            if _, ok := existingMap[d]; !ok {
                toInsert = append(toInsert, d)
            }
        }
        for d := range existingMap {
            if _, ok := desiredMap[d]; !ok {
                toDelete = append(toDelete, d)
            }
        }

        // batch insert (если есть) — использую unnest для передачи массива
        if len(toInsert) > 0 {
            // INSERT .. SELECT d, $1 FROM unnest($2::int[]) AS d
            if _, err := tx.Exec(ctx, `
                INSERT INTO doctor_patients (doctor_id, patient_id)
                SELECT d, $1 FROM unnest($2::int[]) AS d
                ON CONFLICT DO NOTHING
            `, id, toInsert); err != nil {
                return 0, fmt.Errorf("insert doctor links: %w", err)
            }
        }

        // delete лишних связей (если есть)
        if len(toDelete) > 0 {
            if _, err := tx.Exec(ctx, `
                DELETE FROM doctor_patients
                WHERE patient_id = $1 AND doctor_id = ANY($2)
            `, id, toDelete); err != nil {
                return 0, fmt.Errorf("delete doctor links: %w", err)
            }
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return 0, fmt.Errorf("commit tx: %w", err)
    }
    return id, nil
}

func (r *Patient) DeletePatient(ctx context.Context, id int) (int, error) {
	const op = "repo.Patient.DeletePatient"

	sql := `DELETE FROM patients WHERE id = $1`

	if _, err := r.Exec(ctx, sql, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w", op, ErrNotFoundPatient)
		}
		return 0, fmt.Errorf("%s: failed to delete patient: %w", op, err)
	}

	logger.Infof("%s: delete patient id: %d", op, id)
	return id, nil
}