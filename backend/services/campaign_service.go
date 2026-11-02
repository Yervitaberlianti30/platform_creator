package services

import (
	"database/sql"
	"errors"
)

type CampaignService struct {
	DB *sql.DB
}

func NewCampaignService(db *sql.DB) *CampaignService {
	return &CampaignService{
		DB: db,
	}
}

type Campaign struct {
	IDCampaign int
	IDUser     int
	IDBuku     int
	Nama       string
	Brief      string
	Ketentuan  string
	Periode    string
	Reward     string
	Status     string
}

func (s *CampaignService) CreateCampaign(
	idUser int,
	idBuku int,
	nama string,
	brief string,
	ketentuan string,
	periode string,
	reward string,
) (int64, error) {

	query := `
		INSERT INTO campaign
		(id_user, id_buku, nama_campaign, brief, ketentuan, periode, reward, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'aktif')
	`

	result, err := s.DB.Exec(
		query,
		idUser,
		idBuku,
		nama,
		brief,
		ketentuan,
		periode,
		reward,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (s *CampaignService) GetCampaignByID(idCampaign int) (*Campaign, error) {

	var campaign Campaign

	query := `
		SELECT
			id_campaign,
			id_user,
			id_buku,
			nama_campaign,
			brief,
			ketentuan,
			periode,
			reward,
			status
		FROM campaign
		WHERE id_campaign = ?
	`

	err := s.DB.QueryRow(query, idCampaign).Scan(
		&campaign.IDCampaign,
		&campaign.IDUser,
		&campaign.IDBuku,
		&campaign.Nama,
		&campaign.Brief,
		&campaign.Ketentuan,
		&campaign.Periode,
		&campaign.Reward,
		&campaign.Status,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("campaign tidak ditemukan")
	}

	if err != nil {
		return nil, err
	}

	return &campaign, nil
}

func (s *CampaignService) DeleteCampaign(idCampaign int, idUser int) error {

	query := `
		DELETE FROM campaign
		WHERE id_campaign = ? AND id_user = ?
	`

	result, err := s.DB.Exec(query, idCampaign, idUser)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("campaign tidak ditemukan atau bukan milik user")
	}

	return nil
}