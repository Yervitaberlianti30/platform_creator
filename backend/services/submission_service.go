package services

import (
	"database/sql"
	"errors"
	"time"
)

type SubmissionService struct {
	DB *sql.DB
}

func NewSubmissionService(db *sql.DB) *SubmissionService {
	return &SubmissionService{
		DB: db,
	}
}

type SubmissionRequest struct {
	IDJoin        int
	Platform      string
	ContentURL    string
	JudulKonten   string
	TanggalUpload string
}

func (s *SubmissionService) KirimKonten(
	idUser int,
	request SubmissionRequest,
) (int64, error) {

	var idJoin int

	queryJoin := `
		SELECT id_join
		FROM campaign_join
		WHERE id_join = ?
		AND id_user = ?
	`

	err := s.DB.QueryRow(
		queryJoin,
		request.IDJoin,
		idUser,
	).Scan(&idJoin)

	if err == sql.ErrNoRows {
		return 0, errors.New("creator tidak mengikuti campaign ini")
	}

	if err != nil {
		return 0, err
	}

	switch request.Platform {
	case "tiktok", "instagram":
	default:
		return 0, errors.New("platform tidak valid")
	}

	tanggalUpload, err := time.Parse(
		"2006-01-02",
		request.TanggalUpload,
	)

	if err != nil {
		return 0, errors.New("format tanggal tidak valid")
	}

	query := `
		INSERT INTO submissions
		(
			id_join,
			platform,
			content_url,
			judul_konten,
			tanggal_upload,
			status
		)
		VALUES (?, ?, ?, ?, ?, 'menunggu')
	`

	result, err := s.DB.Exec(
		query,
		idJoin,
		request.Platform,
		request.ContentURL,
		request.JudulKonten,
		tanggalUpload,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}