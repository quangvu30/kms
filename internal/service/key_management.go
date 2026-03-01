package service

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"time"

	"kms/internal/model"
	"kms/internal/repository"

	"github.com/google/uuid"
)

// KeyManagementService handles business logic for key management
type KeyManagementService struct {
	repo *repository.KeyManagementRepository
}

func NewKeyManagementService(repo *repository.KeyManagementRepository) *KeyManagementService {
	return &KeyManagementService{repo: repo}
}

// GenerateECDSAKey generates a new ECDSA key pair
func (s *KeyManagementService) GenerateECDSAKey(createdBy string) (*model.KeyManagement, error) {
	// Generate ECDSA private key using P-256 curve
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate ECDSA key: %w", err)
	}

	// Marshal private key
	privBytes, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	// Marshal public key
	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	// Get the latest version for ECDSA keys
	latestKey, err := s.repo.GetLatestByType("ECDSA")
	version := 1
	if err == nil && latestKey != nil {
		version = latestKey.Version + 1
	}

	// Create key management record
	keyManagement := &model.KeyManagement{
		ID:        uuid.New().String(),
		Type:      "ECDSA",
		Priv:      base64.StdEncoding.EncodeToString(privBytes),
		Pub:       base64.StdEncoding.EncodeToString(pubBytes),
		Version:   version,
		CreatedAt: time.Now(),
		CreatedBy: createdBy,
	}

	// Save to database
	if err := s.repo.Create(keyManagement); err != nil {
		return nil, fmt.Errorf("failed to save ECDSA key: %w", err)
	}

	return keyManagement, nil
}

// GenerateECDHKey generates a new ECDH key pair
func (s *KeyManagementService) GenerateECDHKey(createdBy string) (*model.KeyManagement, error) {
	// Generate ECDH private key using P-256 curve
	// ECDH uses the same key generation as ECDSA but for key exchange
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate ECDH key: %w", err)
	}

	// Marshal private key
	privBytes, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	// Marshal public key
	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	// Get the latest version for ECDH keys
	latestKey, err := s.repo.GetLatestByType("ECDH")
	version := 1
	if err == nil && latestKey != nil {
		version = latestKey.Version + 1
	}

	// Create key management record
	keyManagement := &model.KeyManagement{
		ID:        uuid.New().String(),
		Type:      "ECDH",
		Priv:      base64.StdEncoding.EncodeToString(privBytes),
		Pub:       base64.StdEncoding.EncodeToString(pubBytes),
		Version:   version,
		CreatedAt: time.Now(),
		CreatedBy: createdBy,
	}

	// Save to database
	if err := s.repo.Create(keyManagement); err != nil {
		return nil, fmt.Errorf("failed to save ECDH key: %w", err)
	}

	return keyManagement, nil
}

// GetKeyByID retrieves a key by its ID
func (s *KeyManagementService) GetKeyByID(id string) (*model.KeyManagement, error) {
	return s.repo.GetByID(id)
}

// GetLatestKeyByType retrieves the latest key of a specific type
func (s *KeyManagementService) GetLatestKeyByType(keyType string) (*model.KeyManagement, error) {
	return s.repo.GetLatestByType(keyType)
}
