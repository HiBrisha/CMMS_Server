package domain

type AuthRepository interface {
	GetByUsername(username string) (*User, error)
	IncrementFailedAttempts(agentID int64) (int, error)
	ResetFailedAttemptsAndUpdateLastLogin(agentID int64) error
	LockAccount(agentID int64) error
}
