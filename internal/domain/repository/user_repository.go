package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/skryfon/collex/internal/domain/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) // Changed to uuid.UUID
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uuid.UUID) error // Changed to uuid.UUID
	List(ctx context.Context, limit, offset int) ([]*entity.User, error)
}
