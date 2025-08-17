package services

import (
	"bank-api/internal/models"
	"bank-api/internal/repositories"
	"bank-api/internal/utils"
	"context"
	"github.com/google/uuid"
)

type CardService struct {
	cardRepo       repositories.CardRepository
	hmacKey        []byte
	pgpPubKeyPath  string
	pgpPrivKeyPath string
	pgpPassphrase  string
}

func NewCardService(cardRepo repositories.CardRepository, hmacKey []byte, pubKeyPath, privKeyPath, passphrase string) *CardService {
	return &CardService{
		cardRepo:       cardRepo,
		hmacKey:        hmacKey,
		pgpPubKeyPath:  pubKeyPath,
		pgpPrivKeyPath: privKeyPath,
		pgpPassphrase:  passphrase,
	}
}

// GenerateCard генерирует и сохраняет новую виртуальную карту
func (s *CardService) GenerateCard(ctx context.Context, accountID string, cardNumber string, expiry string, cvv string) (*models.Card, error) {
	encryptedNumber, err := utils.PGPEncrypt([]byte(cardNumber), s.pgpPubKeyPath)
	if err != nil {
		return nil, err
	}
	encryptedExpiry, err := utils.PGPEncrypt([]byte(expiry), s.pgpPubKeyPath)
	if err != nil {
		return nil, err
	}
	cvvHashBytes, err := utils.HashPassword(cvv)
	if err != nil {
		return nil, err
	}
	cvvHash := string(cvvHashBytes)

	hmacVal := utils.ComputeHMAC(cardNumber, s.hmacKey)

	card := &models.Card{
		ID:        uuid.NewString(),
		AccountID: accountID,
		NumberPGP: encryptedNumber,
		ExpiryPGP: encryptedExpiry,
		CVVHash:   cvvHash,
		HMAC:      hmacVal,
	}

	if err := s.cardRepo.Create(ctx, card); err != nil {
		return nil, err
	}

	return card, nil
}

// DecryptCardData расшифровывает номер и срок карты (для владельца)
func (s *CardService) DecryptCardData(card *models.Card) (string, string, error) {
	number, err := utils.PGPDecrypt(card.NumberPGP, s.pgpPrivKeyPath, s.pgpPassphrase)
	if err != nil {
		return "", "", err
	}
	expiry, err := utils.PGPDecrypt(card.ExpiryPGP, s.pgpPrivKeyPath, s.pgpPassphrase)
	if err != nil {
		return "", "", err
	}
	return string(number), string(expiry), nil
}

// VerifyCardHMAC проверяет целостность данных карты
func (s *CardService) VerifyCardHMAC(card *models.Card) (bool, error) {
	number, err := utils.PGPDecrypt(card.NumberPGP, s.pgpPrivKeyPath, s.pgpPassphrase)
	if err != nil {
		return false, err
	}
	return utils.VerifyHMAC(string(number), s.hmacKey, card.HMAC), nil
}

// GetCardsByAccount возвращает все карты аккаунта
func (s *CardService) GetCardsByAccount(ctx context.Context, accountID string) ([]*models.Card, error) {
	return s.cardRepo.ListByAccount(ctx, accountID)
}

// VerifyCVV проверяет CVV
func (s *CardService) VerifyCVV(cvv string, cvvHash string) error {
	return utils.CheckPasswordHash(cvv, cvvHash)
}
