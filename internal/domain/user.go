package domain

import (
	"context"
	"time"

	"github.com/faizkhan-06/weir/internal/platform/idgen"
	"github.com/uptrace/bun"
)

type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID                 int64      `bun:"id,pk" json:"id,string"`
	Email              string     `bun:"email,unique,notnull" json:"email"`
	PasswordHash       string     `bun:"password_hash,notnull" json:"-"`
	MustChangePassword bool       `bun:"must_change_password,notnull,default:false" json:"must_change_password"`
	IsActive           bool       `bun:"is_active,notnull,default:true" json:"is_active"`
	IsDeleted          bool       `bun:"is_deleted,notnull,default:false" json:"is_deleted"`
	CreatedAt          time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt          time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp" json:"updated_at"`
	DeletedAt          *time.Time `bun:"deleted_at,soft_delete,nullzero" json:"deleted_at,omitempty"`
}

var _ bun.BeforeAppendModelHook = (*User)(nil)

func (u *User) BeforeAppendModel(ctx context.Context, query bun.Query) error {
	switch q := query.(type) {
	case *bun.InsertQuery:
		if u.ID == 0 {
			u.ID = idgen.NextID()
		}
	case *bun.UpdateQuery:
		u.UpdatedAt = time.Now()
		q.Column("updated_at")
	}
	return nil
}
