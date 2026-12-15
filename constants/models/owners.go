package models

import "time"

// type Owner struct {
// 	ID string `json:"id" bson:"_id,omitempty"`

// 	// Login account linked to this owner
// 	UserID string `json:"user_id" bson:"user_id"`

// 	// Owner information
// 	Name    string `json:"name" bson:"name"`
// 	Phone   string `json:"phone" bson:"phone"`
// 	Email   string `json:"email" bson:"email"`
// 	Address string `json:"address" bson:"address"`

// 	// Contact person information
// 	ContactPersonName  string `json:"contact_person_name" bson:"contact_person_name"`
// 	ContactPersonPhone string `json:"contact_person_phone" bson:"contact_person_phone"`
// 	ContactPersonEmail string `json:"contact_person_email" bson:"contact_person_email"`

// 	// Admin-controlled status
// 	Status    string `json:"status" bson:"status"`
// 	IsActive  bool   `json:"is_active" bson:"is_active"`
// 	IsEnabled bool   `json:"is_enabled" bson:"is_enabled"`
// 	IsBanned  bool   `json:"is_banned" bson:"is_banned"`

// 	// Audit fields
// 	RegisteredAt time.Time `json:"registered_at" bson:"registered_at"`
// 	UpdatedAt    time.Time `json:"updated_at" bson:"updated_at"`

// 	IsDeleted bool       `json:"is_deleted" bson:"is_deleted"`
// 	DeletedAt *time.Time `json:"deleted_at,omitempty" bson:"deleted_at,omitempty"`
// }

type Owner struct {
	ID string `json:"id" bson:"_id,omitempty"`
	// UserID string `json:"user_id" bson:"user_id"`

	// Owner information
	Name    string `json:"name" bson:"name"`
	Phone   string `json:"phone" bson:"phone"`
	Email   string `json:"email" bson:"email"`
	Address string `json:"address" bson:"address"`

	// Contact person information
	ContactPersonName  string `json:"contact_person_name" bson:"contact_person_name"`
	ContactPersonPhone string `json:"contact_person_phone" bson:"contact_person_phone"`

	// Authentication and authorization
	PasswordHash string `json:"-" bson:"password_hash"`
	Role         string `json:"role" bson:"role"`
	Status       bool   `json:"status" bson:"status"`

	// Audit fields
	RegisteredAt time.Time  `json:"registered_at" bson:"registered_at"`
	CreatedAt    time.Time  `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" bson:"updated_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty" bson:"last_login_at,omitempty"`

	// Soft delete
	IsDeleted bool       `json:"is_deleted" bson:"is_deleted"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" bson:"deleted_at,omitempty"`
}
