package biz

import (
	"context"

	"github.com/go-kratos/kratos-layout/internal/domain"
	v1 "github.com/go-kratos/kratos-layout/internal/gen/api/user/v1"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

// UserUsecase 用户用例
type UserUsecase struct {
	repo domain.UserRepo
	log  *log.Helper
}

var _ domain.UserUsecase = (*UserUsecase)(nil)

// NewUserUsecase 创建用户用例实例
func NewUserUsecase(repo domain.UserRepo, logger log.Logger) domain.UserUsecase {
	return &UserUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *UserUsecase) Create(ctx context.Context, u *domain.User) (*domain.User, error) {
	if err := u.Validate(); err != nil {
		return nil, err
	}
	return uc.repo.Create(ctx, u)
}

func (uc *UserUsecase) Update(ctx context.Context, u *domain.User) error {
	return uc.repo.Update(ctx, u)
}

func (uc *UserUsecase) Delete(ctx context.Context, id uint64) error {
	return uc.repo.Delete(ctx, id)
}

func (uc *UserUsecase) Get(ctx context.Context, id uint64) (*domain.User, error) {
	user, err := uc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, v1.ErrorUserNotFound("user with id %d not found", id)
		}
		return nil, err
	}
	return user, nil
}

func (uc *UserUsecase) List(ctx context.Context, pageNum, pageSize int32) ([]*domain.User, int, error) {
	return uc.repo.List(ctx, pageNum, pageSize)
}
