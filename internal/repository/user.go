package repository

import (
	"database/sql"
	"time"

	"back-end/internal/domain"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

// -------------------------------------------------------
// GetByID
// -------------------------------------------------------
func (r *userRepository) GetByID(id int64) (*domain.User, error) {

	query := `
		SELECT agent_id, username, full_name, email, phone,
		       role_id, department_id, shift, is_active, is_locked,
		       failed_attempts, last_login_at, created_at, updated_at
		FROM agents
		WHERE agent_id = @p1
	`

	row := r.db.QueryRow(query, id)
	return scanUser(row)
}

// -------------------------------------------------------
// GetAll
// -------------------------------------------------------
func (r *userRepository) GetAll() ([]*domain.User, error) {

	query := `
		SELECT agent_id, username, full_name, email, phone,
		       role_id, department_id, shift, is_active, is_locked,
		       failed_attempts, last_login_at, created_at, updated_at
		FROM agents
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []*domain.User{}

	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// -------------------------------------------------------
// Create
// -------------------------------------------------------
func (r *userRepository) Create(u *domain.User) error {
	query := `
		INSERT INTO agents (
			username, password_hash, full_name, email, phone,
			role_id, department_id, shift, is_active,
			is_locked, failed_attempts, created_at, updated_at
		)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, 0, 0, @p10, @p10)
	`

	now := time.Now()

	_, err := r.db.Exec(
		query,
		u.Username,
		u.PasswordHash,
		u.FullName,
		u.Email,
		u.Phone,
		u.RoleID,
		u.DepartmentID,
		u.Shift,
		u.IsActive,
		now, // created_at & updated_at
	)
	return err
}
