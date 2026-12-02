package service

import (
	"context"
	"errors"
	"time"

	"github.com/mbrysin/PingTower/services/auth/repo"
	"github.com/mbrysin/PingTower/services/auth/token"
)

const refreshTokenTTL = 30 * 24 * time.Hour

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

type RefreshTokenRepository interface {
	Create(ctx context.Context, userID int, tokenHash []byte, expiresAt time.Time) error
	Rotate(ctx context.Context, oldHash, newHash []byte, expiresAt time.Time) (int, error)
	Revoke(ctx context.Context, tokenHash []byte) error
}

type RefreshService struct {
	tokens RefreshTokenRepository
}

func NewRefreshService(tokens RefreshTokenRepository) *RefreshService {
	return &RefreshService{tokens: tokens}
}

func (s *RefreshService) Create(ctx context.Context, userID int) (string, error) {
	raw, hash, err := token.NewRefreshToken()
	if err != nil {
		return "", err
	}

	if err := s.tokens.Create(ctx, userID, hash, time.Now().Add(refreshTokenTTL)); err != nil {
		return "", err
	}

	return raw, nil
}

func (s *RefreshService) Rotate(ctx context.Context, raw string) (int, string, error) {
	oldHash := token.HashRefreshToken(raw)

	newRaw, newHash, err := token.NewRefreshToken()
	if err != nil {
		return 0, "", err
	}

	userID, err := s.tokens.Rotate(
		ctx,
		oldHash,
		newHash,
		time.Now().Add(refreshTokenTTL),
	)
	if errors.Is(err, repo.ErrRefreshTokenInvalid) {
		return 0, "", ErrInvalidRefreshToken
	}
	if err != nil {
		return 0, "", err
	}

	return userID, newRaw, nil
}

func (s *RefreshService) Revoke(ctx context.Context, raw string) error {
	return s.tokens.Revoke(ctx, token.HashRefreshToken(raw))
}
