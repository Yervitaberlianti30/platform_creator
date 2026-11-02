package services

import (
	"database/sql"
	"errors"
)

type AuthService struct {
	DB *sql.DB
}

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{
		DB: db,
	}
}

type LoginResult struct {
	IDUser   int
	Nama     string
	Email    string
	Role     string
}

func (s *AuthService) Login(email string, password string) (*LoginResult, error) {
	var result LoginResult

	query := `
		SELECT id_user, nama, email, role
		FROM users
		WHERE email = ? AND password = ?
		LIMIT 1
	`

	err := s.DB.QueryRow(
		query,
		email,
		password,
	).Scan(
		&result.IDUser,
		&result.Nama,
		&result.Email,
		&result.Role,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("email atau password salah")
	}

	if err != nil {
		return nil, err
	}

	return &result, nil
}