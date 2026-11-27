package telegram

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gotd/td/session"
)

type PostgresSessionStorage struct {
	DB     *sql.DB
	UserID string
	Cipher *SessionCipher
}

var _ session.Storage = (*PostgresSessionStorage)(nil)

func (s *PostgresSessionStorage) LoadSession(
	ctx context.Context,
) ([]byte, error) {

	var encrypted []byte

	err := s.DB.QueryRowContext(
		ctx,
		`SELECT session_data
		 FROM telegram_sessions
		 WHERE user_id = $1`,
		s.UserID,
	).Scan(&encrypted)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, session.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return s.Cipher.Decrypt(s.UserID, encrypted)
}

func (s *PostgresSessionStorage) StoreSession(
	ctx context.Context,
	data []byte,
) error {

	encrypted, err := s.Cipher.Encrypt(s.UserID, data)
	if err != nil {
		return err
	}

	_, err = s.DB.ExecContext(
		ctx,
		`INSERT INTO telegram_sessions
			(user_id, session_data, updated_at)
		 VALUES ($1, $2, NOW())
		 ON CONFLICT (user_id)
		 DO UPDATE SET
			session_data = EXCLUDED.session_data,
			updated_at = NOW()`,
		s.UserID,
		encrypted,
	)

	return err
}