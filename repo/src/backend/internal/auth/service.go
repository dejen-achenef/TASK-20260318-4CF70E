package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"pharma-compliance-platform/src/backend/internal/security"
)

var (
	ErrPasswordTooShort = errors.New("password too short")
	ErrInvalidCreds     = errors.New("invalid credentials")
	ErrInvalidToken     = errors.New("invalid token")
)

type Service struct {
	repo      Repository
	tokenHash string
	indexKey  string
	encryptor *security.Encryptor
}

func NewService(repo Repository, tokenPepper, indexPepper string, encryptor *security.Encryptor) *Service {
	return &Service{
		repo:      repo,
		tokenHash: tokenPepper,
		indexKey:  indexPepper,
		encryptor: encryptor,
	}
}

func (s *Service) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	if len(password) < 8 {
		return nil, ErrPasswordTooShort
	}

	userID, passwordHash, err := s.repo.GetUserCredentialsByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidCreds
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCreds
	}

	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(SessionTTL)
	if err := s.repo.StoreSession(ctx, userID, HashToken(token, s.tokenHash), expiresAt); err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Service) ValidateToken(ctx context.Context, token string) (int64, error) {
	userID, err := s.repo.ResolveUserByToken(ctx, HashToken(token, s.tokenHash), time.Now())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrInvalidToken
		}
		return 0, err
	}
	return userID, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repo.RevokeSession(ctx, HashToken(token, s.tokenHash), time.Now())
}

func (s *Service) CurrentUser(ctx context.Context, userID int64) (*CurrentUser, error) {
	username, phoneEnc, idEnc, err := s.repo.GetCurrentUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	phone := ""
	if phoneEnc != "" {
		phone, _ = s.encryptor.Decrypt(phoneEnc)
	}
	idNum := ""
	if idEnc != "" {
		idNum, _ = s.encryptor.Decrypt(idEnc)
	}

	return &CurrentUser{
		UserID:         userID,
		Username:       username,
		PhoneMasked:    security.MaskPhone(phone),
		IDNumberMasked: security.MaskIDNumber(idNum),
	}, nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (s *Service) FindUserByPhone(ctx context.Context, phone string) (int64, error) {
	return s.repo.FindUserIDByPhoneIndex(ctx, security.BuildSecureIndex(phone, s.indexKey))
}

func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}
