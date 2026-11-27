

package telegram

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

type SessionCipher struct {
	aead cipher.AEAD
}

func NewSessionCipher(key string) (*SessionCipher, error) {
	decodedKey, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, err
	}

	// AES-256 requires exactly 32 bytes.
	if len(decodedKey) != 32 {
		return nil, errors.New("encryption key must be 32 bytes")
	}

	block, err := aes.NewCipher(decodedKey)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &SessionCipher{
		aead: aead,
	}, nil
}

// Encrypt Telegram session data.
func (c *SessionCipher) Encrypt(
	userID string,
	data []byte,
) ([]byte, error) {

	nonce := make([]byte, c.aead.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Bind encrypted data to its SIGNAL user.
	result := append([]byte{}, nonce...)

	result = c.aead.Seal(
		result,
		nonce,
		data,
		[]byte(userID),
	)

	return result, nil
}

// Decrypt Telegram session data.
func (c *SessionCipher) Decrypt(
	userID string,
	data []byte,
) ([]byte, error) {

	nonceSize := c.aead.NonceSize()

	if len(data) < nonceSize+c.aead.Overhead() {
		return nil, errors.New("invalid encrypted session data")
	}

	nonce := data[:nonceSize]
	ciphertext := data[nonceSize:]

	return c.aead.Open(
		nil,
		nonce,
		ciphertext,
		[]byte(userID),
	)
}