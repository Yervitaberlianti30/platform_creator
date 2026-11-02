package services

import (
	"database/sql"
	"errors"
)

type PerformaService struct {
	DB *sql.DB
}

func NewPerformaService(db *sql.DB) *PerformaService {
	return &PerformaService{
		DB: db,
	}
}

type Performa struct {
	IDPerforma   int
	IDSubmission int
	Views        int
	Likes        int
	Comments     int
	Shares       int
}

func (s *PerformaService) SimpanPerforma(
	idSubmission int,
	views int,
	likes int,
	comments int,
	shares int,
) error {

	var exists int

	err := s.DB.QueryRow(
		`SELECT id_submission FROM submissions WHERE id_submission = ?`,
		idSubmission,
	).Scan(&exists)

	if err == sql.ErrNoRows {
		return errors.New("submission tidak ditemukan")
	}

	if err != nil {
		return err
	}

	var idPerforma int

	err = s.DB.QueryRow(
		`SELECT id_performa FROM performa WHERE id_submission = ?`,
		idSubmission,
	).Scan(&idPerforma)

	if err == sql.ErrNoRows {

		query := `
			INSERT INTO performa
			(
				id_submission,
				views,
				likes,
				comments,
				shares
			)
			VALUES (?, ?, ?, ?, ?)
		`

		_, err = s.DB.Exec(
			query,
			idSubmission,
			views,
			likes,
			comments,
			shares,
		)

		return err
	}

	if err != nil {
		return err
	}
	query := `
		UPDATE performa
		SET
			views = ?,
			likes = ?,
			comments = ?,
			shares = ?
		WHERE id_submission = ?
	`

	_, err = s.DB.Exec(
		query,
		views,
		likes,
		comments,
		shares,
		idSubmission,
	)

	return err
}

func (s *PerformaService) GetPerformaBySubmission(
	idSubmission int,
) (*Performa, error) {

	var performa Performa

	query := `
		SELECT
			id_performa,
			id_submission,
			views,
			likes,
			comments,
			shares
		FROM performa
		WHERE id_submission = ?
	`

	err := s.DB.QueryRow(
		query,
		idSubmission,
	).Scan(
		&performa.IDPerforma,
		&performa.IDSubmission,
		&performa.Views,
		&performa.Likes,
		&performa.Comments,
		&performa.Shares,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("data performa belum tersedia")
	}

	if err != nil {
		return nil, err
	}

	return &performa, nil
}