package repository

import (
	"database/sql"
	"errors"
	"time"

	"back-end/internal/domain"
)

type authRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) domain.AuthRepository {
	return &authRepository{db: db}
}

// -------------------------------------------------------
// GetByUsername
// -------------------------------------------------------
func (r *authRepository) GetByUsername(username string) (*domain.User, error) {

	query := `
		SELECT agent_id, username, password_hash, full_name, email, phone,
		       role_id, department_id, shift, is_active, is_locked,
		       failed_attempts, last_login_at, created_at, updated_at
		FROM agents
		WHERE username = @p1
	`

	row := r.db.QueryRow(query, username)
	user, err := scanAuthUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}

// -------------------------------------------------------
// IncrementFailedAttempts
// -------------------------------------------------------
func (r *authRepository) IncrementFailedAttempts(agentID int64) (int, error) {

	// SQL Server hỗ trợ OUTPUT
	query := `
		UPDATE agents
		SET failed_attempts = failed_attempts + 1
		OUTPUT INSERTED.failed_attempts
		WHERE agent_id = @p1
	`

	var newCount int
	err := r.db.QueryRow(query, agentID).Scan(&newCount)
	if err != nil {
		return 0, err
	}

	return newCount, nil
}

// -------------------------------------------------------
// ResetFailedAttemptsAndUpdateLastLogin
// -------------------------------------------------------
func (r *authRepository) ResetFailedAttemptsAndUpdateLastLogin(agentID int64) error {

	query := `
		UPDATE agents
		SET failed_attempts = 0,
		    last_login_at = @p1
		WHERE agent_id = @p2
	`

	_, err := r.db.Exec(query, time.Now(), agentID)
	return err
}

// -------------------------------------------------------
// LockAccount
// -------------------------------------------------------
func (r *authRepository) LockAccount(agentID int64) error {

	query := `
		UPDATE agents
		SET is_locked = 1
		WHERE agent_id = @p1
	`

	_, err := r.db.Exec(query, agentID)
	return err
}
