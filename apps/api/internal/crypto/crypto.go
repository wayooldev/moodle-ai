package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
)

var hexKey = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// Encrypted is the persisted wstoken encoding: ciphertext||tag and nonce, both base64.
type Encrypted struct {
	Ciphertext string
	Nonce      string
}

func encryptionKey() ([]byte, error) {
	raw := os.Getenv("TOKEN_ENCRYPTION_KEY")
	if raw == "" {
		return nil, fmt.Errorf("TOKEN_ENCRYPTION_KEY is required")
	}
	if hexKey.MatchString(raw) {
		return hex.DecodeString(raw)
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:], nil
}

// EncryptSecret encrypts plaintext with AES-256-GCM using the process key.
func EncryptSecret(plaintext string) (Encrypted, error) {
	key, err := encryptionKey()
	if err != nil {
		return Encrypted{}, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return Encrypted{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return Encrypted{}, err
	}
	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return Encrypted{}, err
	}
	sealed := gcm.Seal(nil, nonce, []byte(plaintext), nil)
	return Encrypted{
		Ciphertext: base64.StdEncoding.EncodeToString(sealed),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
	}, nil
}

// DecryptSecret opens a ciphertext||tag payload. Tampering fails closed.
func DecryptSecret(ciphertextB64, nonceB64 string) (string, error) {
	key, err := encryptionKey()
	if err != nil {
		return "", err
	}
	buf, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return "", err
	}
	nonce, err := base64.StdEncoding.DecodeString(nonceB64)
	if err != nil {
		return "", err
	}
	if len(buf) < 16 {
		return "", fmt.Errorf("ciphertext too short")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plain, err := gcm.Open(nil, nonce, buf, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
