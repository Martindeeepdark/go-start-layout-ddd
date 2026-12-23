package repository

import (
	"context"

	"go-start-layout-ddd/internal/domain/user/entity"
)

type UserRepository interface {
	Save(ctx context.Context, user *entity.User) (*entity.User, error)
}
