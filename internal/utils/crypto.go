package utils

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/openpgp"
	"io/ioutil"
	"os"
)

func HashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

func CheckPasswordHash(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// ComputeHMAC создаёт HMAC-SHA256 от данных с ключом
func ComputeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// PGPEncrypt шифрует данные с использованием PGP публичного ключа
func PGPEncrypt(plaintext []byte, pubKeyPath string) ([]byte, error) {
	keyFile, err := os.Open(pubKeyPath)
	if err != nil {
		return nil, err
	}
	defer keyFile.Close()

	entities, err := openpgp.ReadArmoredKeyRing(keyFile)
	if err != nil {
		return nil, err
	}

	var encrypted bytes.Buffer
	writer, err := openpgp.Encrypt(&encrypted, entities, nil, nil, nil)
	if err != nil {
		return nil, err
	}

	_, err = writer.Write(plaintext)
	if err != nil {
		return nil, err
	}

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	return encrypted.Bytes(), nil
}

// PGPDecrypt расшифровывает данные с использованием приватного ключа и пароля
func PGPDecrypt(ciphertext []byte, privKeyPath string, passphrase string) ([]byte, error) {
	keyFile, err := os.Open(privKeyPath)
	if err != nil {
		return nil, err
	}
	defer keyFile.Close()

	entityList, err := openpgp.ReadArmoredKeyRing(keyFile)
	if err != nil {
		return nil, err
	}
	entity := entityList[0]

	if entity.PrivateKey.Encrypted {
		err = entity.PrivateKey.Decrypt([]byte(passphrase))
		if err != nil {
			return nil, err
		}
	}

	for _, subKey := range entity.Subkeys {
		if subKey.PrivateKey != nil && subKey.PrivateKey.Encrypted {
			err = subKey.PrivateKey.Decrypt([]byte(passphrase))
			if err != nil {
				return nil, err
			}
		}
	}

	md, err := openpgp.ReadMessage(bytes.NewReader(ciphertext), entityList, nil, nil)
	if err != nil {
		return nil, err
	}

	decBytes, err := ioutil.ReadAll(md.UnverifiedBody)
	if err != nil {
		return nil, err
	}

	// Проверка подписи при необходимости: пропущено - можно добавить

	return decBytes, nil
}

// Проверка валидности и целостности (HMAC)
func VerifyHMAC(data string, secret []byte, hmacToCompare string) bool {
	computedHmac := ComputeHMAC(data, secret)
	return hmac.Equal([]byte(computedHmac), []byte(hmacToCompare))
}
