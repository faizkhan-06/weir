package users

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/faizkhan-06/weir/internal/domain"
	"github.com/faizkhan-06/weir/internal/platform/auth"
)

type Service struct {
	repo       *Repository
	hasher     *auth.Hasher
	jwt        *auth.JWT
	refreshTTL time.Duration
}

func NewService(repo *Repository, hasher *auth.Hasher, jwt *auth.JWT, refreshTTL time.Duration) *Service {
	return &Service{repo: repo, hasher: hasher, jwt: jwt, refreshTTL: refreshTTL}
}

type TokenPair struct {
	AccessToken  string
	ExpiresIn    time.Duration
	RefreshToken string
}

type LoginResult struct {
	User   *domain.User
	Tokens *TokenPair
}

func normalizeEmail(e string) string {
	return strings.ToLower(strings.TrimSpace(e))
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func (s *Service) Login(ctx context.Context, req LoginRequest, userAgent, ip string) (*LoginResult, error) {
	user, err := s.repo.FindByEmail(ctx, normalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			s.hasher.VerifyDummy(req.Password) // same timing as a wrong password
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	ok, err := s.hasher.Verify(req.Password, user.PasswordHash)
	if err != nil {
		return nil, err // corrupted hash in DB -> 500
	}
	if !ok {
		return nil, ErrInvalidCredentials
	}

	// Only checked after the password is correct, so strangers
	// can't learn which accounts are disabled.
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	tokens, err := s.issueTokens(ctx, user.ID, userAgent, ip)
	if err != nil {
		return nil, err
	}
	return &LoginResult{User: user, Tokens: tokens}, nil
}

func (s *Service) Refresh(ctx context.Context, rawToken, userAgent, ip string) (*TokenPair, error) {
	rt, err := s.repo.FindRefreshToken(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, err
	}

	// An already-used token being presented again means it was probably stolen.
	// Kill every session for this user.
	if rt.RevokedAt != nil {
		_ = s.repo.RevokeAllRefreshTokens(ctx, rt.UserID)
		return nil, ErrInvalidRefreshToken
	}
	if time.Now().After(rt.ExpiresAt) {
		return nil, ErrInvalidRefreshToken
	}

	revoked, err := s.repo.RevokeRefreshToken(ctx, rt.ID)
	if err != nil {
		return nil, err
	}
	if !revoked {
		return nil, ErrInvalidRefreshToken // lost a race with another request
	}

	user, err := s.repo.FindByID(ctx, rt.UserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidRefreshToken // user was deleted
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	return s.issueTokens(ctx, user.ID, userAgent, ip)
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	rt, err := s.repo.FindRefreshToken(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil // already gone: logout is idempotent
		}
		return err
	}
	_, err = s.repo.RevokeRefreshToken(ctx, rt.ID)
	return err
}

func (s *Service) LogoutAll(ctx context.Context, userID int64) error {
	return s.repo.RevokeAllRefreshTokens(ctx, userID)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) SeedDefaultUser(ctx context.Context, email, password string) (bool, error) {
	exists, err := s.repo.AnyUserExists(ctx)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return false, err
	}

	u := &domain.User{
		Email:              normalizeEmail(email),
		PasswordHash:       hash,
		IsActive:           true,
		IsDeleted:          false,
		MustChangePassword: true,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, ErrEmailTaken) {
			return false, nil // another instance seeded it first
		}
		return false, err
	}
	return true, nil
}

func (s *Service) issueTokens(ctx context.Context, userID int64, userAgent, ip string) (*TokenPair, error) {
	access, ttl, err := s.jwt.Issue(userID)
	if err != nil {
		return nil, err
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	refresh := base64.RawURLEncoding.EncodeToString(raw)

	rt := &domain.RefreshToken{
		UserID:    userID,
		TokenHash: hashToken(refresh),
		UserAgent: truncate(userAgent, 255),
		IP:        ip,
		ExpiresAt: time.Now().Add(s.refreshTTL),
	}
	if err := s.repo.CreateRefreshToken(ctx, rt); err != nil {
		return nil, err
	}

	return &TokenPair{AccessToken: access, ExpiresIn: ttl, RefreshToken: refresh}, nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
