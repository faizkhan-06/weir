package domain

import (
	"time"

	"github.com/uptrace/bun"
)

type RefreshToken struct {
	bun.BaseModel `bun:"table:refresh_tokens,alias:rt"`

	ID        int64      `bun:"id,pk"`
	UserID    int64      `bun:"user_id,notnull"`
	TokenHash []byte     `bun:"token_hash,notnull"`
	UserAgent string     `bun:"user_agent,notnull"`
	IP        string     `bun:"ip,notnull"`
	CreatedAt time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	ExpiresAt time.Time  `bun:"expires_at,notnull"`
	RevokedAt *time.Time `bun:"revoked_at,nullzero"`
}
