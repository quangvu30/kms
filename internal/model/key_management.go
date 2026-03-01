package model

import "time"

// KeyManagement represents the key_management table
type KeyManagement struct {
	ID        string    `gorm:"type:varchar(36);column:id" json:"id"`
	Type      string    `gorm:"type:varchar(100);column:type" json:"type"`
	Priv      string    `gorm:"type:text;column:priv" json:"-"` // Don't expose private key
	Pub       string    `gorm:"type:text;column:pub" json:"pub,omitempty"`
	Secret    string    `gorm:"type:text;column:secret" json:"-"` // Don't expose secret
	Version   int       `gorm:"not null;default:1;column:version" json:"version"`
	CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`
	CreatedBy string    `gorm:"type:varchar(50);column:created_by" json:"created_by"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
	UpdatedBy string    `gorm:"type:varchar(50);column:updated_by" json:"updated_by"`
}

func (KeyManagement) TableName() string {
	return "key_management"
}
