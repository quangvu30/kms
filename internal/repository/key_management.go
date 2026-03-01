package repository

import (
	"kms/internal/model"

	"gorm.io/gorm"
)

// KeyManagementRepository handles key_management table operations
type KeyManagementRepository struct {
	db *gorm.DB
}

func NewKeyManagementRepository(db *gorm.DB) *KeyManagementRepository {
	return &KeyManagementRepository{db: db}
}

// Create creates a new key in the database
func (r *KeyManagementRepository) Create(key *model.KeyManagement) error {
	return r.db.Create(key).Error
}

// GetByID retrieves a key by its ID
func (r *KeyManagementRepository) GetByID(id string) (*model.KeyManagement, error) {
	var key model.KeyManagement
	err := r.db.Where("id = ?", id).First(&key).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

// GetByType retrieves all keys of a specific type
func (r *KeyManagementRepository) GetByType(keyType string) ([]*model.KeyManagement, error) {
	var keys []*model.KeyManagement
	err := r.db.Where("type = ?", keyType).Find(&keys).Error
	if err != nil {
		return nil, err
	}
	return keys, nil
}

// Update updates an existing key
func (r *KeyManagementRepository) Update(key *model.KeyManagement) error {
	return r.db.Save(key).Error
}

// Delete soft deletes a key by its ID
func (r *KeyManagementRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.KeyManagement{}).Error
}

// GetLatestByType retrieves the latest key of a specific type
func (r *KeyManagementRepository) GetLatestByType(keyType string) (*model.KeyManagement, error) {
	var key model.KeyManagement
	err := r.db.Where("type = ?", keyType).
		Order("created_at DESC").
		First(&key).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

// GetByVersion retrieves a key by type and version
func (r *KeyManagementRepository) GetByVersion(keyType string, version int) (*model.KeyManagement, error) {
	var key model.KeyManagement
	err := r.db.Where("type = ? AND version = ?", keyType, version).First(&key).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

// Count returns the total number of keys in the database
func (r *KeyManagementRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.KeyManagement{}).Count(&count).Error
	return count, err
}
