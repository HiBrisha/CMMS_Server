package usecase

import (
	"errors"
	"time"

	"back-end/internal/domain"
	"back-end/internal/infrastructure/logger"

	"github.com/golang-jwt/jwt/v5"
)

const (
	maxFailedAttempts    = 5
	accessTokenDuration  = 15 * time.Minute
	refreshTokenDuration = 7 * 24 * time.Hour
)

type AuthUsecase struct {
	repo          domain.AuthRepository
	jwtSecret     []byte
	refreshSecret []byte
	log           *logger.Logger
}

func NewAuthUsecase(
	repo domain.AuthRepository,
	secret string,
	refreshSecret string,
	log *logger.Logger,
) *AuthUsecase {

	return &AuthUsecase{
		repo:          repo,
		jwtSecret:     []byte(secret),
		refreshSecret: []byte(refreshSecret),
		log:           log,
	}
}

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAccountLocked      = errors.New("account is locked")
	ErrAccountInactive    = errors.New("account is not active")
)

type AuthTokens struct {
	AccessToken  string
	RefreshToken string
}

func (a *AuthUsecase) Login(username, password string) (*AuthTokens, *domain.User, error) {

	a.log.Info("Login attempt for username=%s", username)

	usr, err := a.repo.GetByUsername(username)
	if err != nil {
		a.log.Error("GetByUsername failed: %v", err)
		return nil, nil, err
	}

	if usr == nil {
		a.log.Warn("Username not found: %s", username)
		return nil, nil, ErrInvalidCredentials
	}

	a.log.Debug("User found: id=%d active=%t locked=%t",
		usr.AgentID, usr.IsActive, usr.IsLocked)

	if !usr.IsActive {
		return nil, nil, ErrAccountInactive
	}

	if usr.IsLocked {
		return nil, nil, ErrAccountLocked
	}

	// bcrypt check
	/*if err := bcrypt.CompareHashAndPassword([]byte(usr.PasswordHash), []byte(password)); err != nil {
		newCount, _ := a.repo.IncrementFailedAttempts(usr.AgentID)

		a.log.Warn("Wrong password for %s | failed_attempts=%d", username, newCount)

		if newCount >= maxFailedAttempts {
			_ = a.repo.LockAccount(usr.AgentID)
			return nil, nil, ErrAccountLocked
		}
		return nil, nil, ErrInvalidCredentials
	}*/

	a.log.Info("Login successful for %s", username)

	_ = a.repo.ResetFailedAttemptsAndUpdateLastLogin(usr.AgentID)

	tokens, err := a.generateTokens(usr)
	if err != nil {
		a.log.Error("generateTokens failed: %v", err)
		return nil, nil, err
	}

	usr.PasswordHash = "" // security

	return tokens, usr, nil
}

func (a *AuthUsecase) generateTokens(usr *domain.User) (*AuthTokens, error) {

	accessClaims := jwt.MapClaims{
		"agent_id": usr.AgentID,
		"username": usr.Username,
		"role_id":  usr.RoleID,
		"exp":      time.Now().Add(accessTokenDuration).Unix(),
		"iat":      time.Now().Unix(),
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessString, err := accessToken.SignedString(a.jwtSecret)
	if err != nil {
		return nil, err
	}

	refreshClaims := jwt.MapClaims{
		"agent_id": usr.AgentID,
		"type":     "refresh",
		"exp":      time.Now().Add(refreshTokenDuration).Unix(),
		"iat":      time.Now().Unix(),
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshString, err := refreshToken.SignedString(a.refreshSecret)
	if err != nil {
		return nil, err
	}

	a.log.Info("Generated access token exp=%d (%s)",
		accessClaims["exp"],
		time.Unix(accessClaims["exp"].(int64), 0).Format(time.RFC3339),
	)

	return &AuthTokens{
		AccessToken:  accessString,
		RefreshToken: refreshString,
	}, nil
}
