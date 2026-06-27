package userdomain

import (
	"time"

	"github.com/google/uuid"
)

type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusDeleted   UserStatus = "deleted"
)

type UserMetadata map[string]interface{}

type User struct {
	ID              uuid.UUID
	InstitutionID   uuid.UUID
	BranchID        uuid.UUID
	Email           string
	PhoneNumber     string
	FirstName       string
	LastName        string
	ProfilePicURL   string
	Status          UserStatus
	IsEmailVerified bool
	IsPhoneVerified bool
	LastLoginAt     *time.Time
	Metadata        UserMetadata
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

// FullName returns combined first and last name
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// IsActive checks if user is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsDeleted checks if user is soft deleted
func (u *User) IsDeleted() bool {
	return u.DeletedAt != nil
}

// IsSuspended checks if user is suspended
func (u *User) IsSuspended() bool {
	return u.Status == UserStatusSuspended
}

type UserRole struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	RoleID        uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	AssignedAt    time.Time
	AssignedBy    uuid.UUID
	RevokedAt     *time.Time
	RevokedBy     *uuid.UUID
}

// IsActive checks if role assignment is currently active
func (ur *UserRole) IsActive() bool {
	return ur.RevokedAt == nil
}

// IsRevoked checks if role assignment has been revoked
func (ur *UserRole) IsRevoked() bool {
	return ur.RevokedAt != nil
}
