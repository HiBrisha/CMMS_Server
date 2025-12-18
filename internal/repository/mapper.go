package repository

import (
	"back-end/internal/domain"
	"database/sql"
)

func scanUser(row interface{ Scan(dest ...any) error }) (*domain.User, error) {
	u := &domain.User{}
	var lastLogin sql.NullTime

	err := row.Scan(
		&u.AgentID,
		&u.Username,
		&u.FullName,
		&u.Email,
		&u.Phone,
		&u.RoleID,
		&u.DepartmentID,
		&u.Shift,
		&u.IsActive,
		&u.IsLocked,
		&u.FailedAttempts,
		&lastLogin,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if lastLogin.Valid {
		t := lastLogin.Time
		u.LastLoginAt = &t
	}

	return u, nil
}

func scanAuthUser(row interface{ Scan(dest ...any) error }) (*domain.User, error) {
	u := &domain.User{}
	var lastLogin sql.NullTime

	err := row.Scan(
		&u.AgentID,
		&u.Username,
		&u.PasswordHash,
		&u.FullName,
		&u.Email,
		&u.Phone,
		&u.RoleID,
		&u.DepartmentID,
		&u.Shift,
		&u.IsActive,
		&u.IsLocked,
		&u.FailedAttempts,
		&lastLogin,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if lastLogin.Valid {
		t := lastLogin.Time
		u.LastLoginAt = &t
	}

	return u, nil
}
