package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

type User struct {
	ID       uint64
	Name     string
	Age      int
	TenantID uint64
}

type UserRepo interface {
	Create(context.Context, *User) (*User, error)
	Update(context.Context, *User) error
	Delete(context.Context, uint64) error
	List(context.Context, int32, int32) ([]*User, int, error)
}

type UserUsecase struct {
	repo UserRepo
	log  *log.Helper
}

func NewUserUsecase(repo UserRepo, logger log.Logger) *UserUsecase {
	return &UserUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *UserUsecase) Create(ctx context.Context, u *User) (*User, error) {
	return uc.repo.Create(ctx, u)
}

func (uc *UserUsecase) Update(ctx context.Context, u *User) error {
	return uc.repo.Update(ctx, u)
}

func (uc *UserUsecase) Delete(ctx context.Context, id uint64) error {
	return uc.repo.Delete(ctx, id)
}

func (uc *UserUsecase) List(ctx context.Context, pageNum, pageSize int32) ([]*User, int, error) {
	return uc.repo.List(ctx, pageNum, pageSize)
}
