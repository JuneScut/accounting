package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
)

const (
	passwordHashIterations = 120000
	sessionDuration        = 30 * 24 * time.Hour
)

type AuthService struct {
	repo *sqlite.AuthRepository
}

func NewAuthService(repo *sqlite.AuthRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Register(ctx context.Context, email string, password string) (domain.AuthSession, error) {
	normalizedEmail, err := normalizeAuthEmail(email)
	if err != nil {
		return domain.AuthSession{}, err
	}
	if err := validatePassword(password); err != nil {
		return domain.AuthSession{}, err
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return domain.AuthSession{}, err
	}
	user, err := s.repo.CreateUser(ctx, normalizedEmail, passwordHash)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.AuthSession{}, errors.New("email already registered")
		}
		return domain.AuthSession{}, err
	}

	return s.createSession(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, email string, password string) (domain.AuthSession, error) {
	normalizedEmail, err := normalizeAuthEmail(email)
	if err != nil {
		return domain.AuthSession{}, errors.New("invalid email or password")
	}

	user, passwordHash, err := s.repo.GetUserByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AuthSession{}, errors.New("invalid email or password")
		}
		return domain.AuthSession{}, err
	}
	if !verifyPassword(password, passwordHash) {
		return domain.AuthSession{}, errors.New("invalid email or password")
	}

	return s.createSession(ctx, user)
}

func (s *AuthService) CurrentUser(ctx context.Context, token string) (domain.User, error) {
	if strings.TrimSpace(token) == "" {
		return domain.User{}, errors.New("missing auth token")
	}
	return s.repo.GetUserBySessionToken(ctx, token, time.Now().UTC())
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	return s.repo.DeleteSession(ctx, token)
}

func (s *AuthService) createSession(ctx context.Context, user domain.User) (domain.AuthSession, error) {
	token, err := randomURLToken(32)
	if err != nil {
		return domain.AuthSession{}, err
	}
	expiresAt := time.Now().UTC().Add(sessionDuration)
	if err := s.repo.CreateSession(ctx, user.ID, token, expiresAt); err != nil {
		return domain.AuthSession{}, err
	}
	return domain.AuthSession{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}

func normalizeAuthEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" {
		return "", errors.New("email is required")
	}
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || !strings.Contains(normalized, ".") {
		return "", errors.New("invalid email")
	}
	return normalized, nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}

func hashPassword(password string) (string, error) {
	salt, err := randomBytes(16)
	if err != nil {
		return "", err
	}
	digest := pbkdf2SHA256([]byte(password), salt, passwordHashIterations, 32)
	return fmt.Sprintf(
		"pbkdf2_sha256$%d$%s$%s",
		passwordHashIterations,
		base64.RawURLEncoding.EncodeToString(salt),
		base64.RawURLEncoding.EncodeToString(digest),
	), nil
}

func verifyPassword(password string, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations <= 0 {
		return false
	}
	salt, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}
	actual := pbkdf2SHA256([]byte(password), salt, iterations, len(expected))
	return hmac.Equal(actual, expected)
}

func pbkdf2SHA256(password []byte, salt []byte, iterations int, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	derived := make([]byte, 0, numBlocks*hashLen)

	for block := 1; block <= numBlocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)

		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		derived = append(derived, t...)
	}

	return derived[:keyLen]
}

func randomURLToken(size int) (string, error) {
	data, err := randomBytes(size)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func randomBytes(size int) ([]byte, error) {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		return nil, err
	}
	return data, nil
}
