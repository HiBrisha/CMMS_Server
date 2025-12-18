package domain

import "time"

type User struct {
	AgentID        int64
	Username       string
	PasswordHash   string
	FullName       string
	Email          string
	Phone          string
	RoleID         int
	DepartmentID   string
	Shift          string
	IsActive       bool
	IsLocked       bool
	FailedAttempts int
	LastLoginAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type UserRepository interface {
	GetByID(id int64) (*User, error)
	GetAll() ([]*User, error)
	Create(u *User) error
}
