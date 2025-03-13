package data

import (
	"context"

	"github.com/go-kratos/kratos-layout/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type userRepo struct {
	data *Data
	log  *log.Helper
}

func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userRepo) Create(ctx context.Context, u *biz.User) (*biz.User, error) {
	po, err := r.data.db.User.Create().
		SetAge(u.Age).
		SetName(u.Name).
		SetTenantID(u.TenantID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &biz.User{
		ID:       uint64(po.ID),
		Name:     po.Name,
		Age:      po.Age,
		TenantID: po.TenantID,
	}, nil
}

func (r *userRepo) Update(ctx context.Context, u *biz.User) error {
	_, err := r.data.db.User.UpdateOneID(int(u.ID)).
		SetAge(u.Age).
		SetName(u.Name).
		Save(ctx)
	return err
}

func (r *userRepo) Delete(ctx context.Context, id uint64) error {
	return r.data.db.User.DeleteOneID(int(id)).Exec(ctx)
}

func (r *userRepo) List(ctx context.Context, pageNum, pageSize int32) ([]*biz.User, int, error) {
	total, err := r.data.db.User.Query().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	offset := (int(pageNum) - 1) * int(pageSize)
	pos, err := r.data.db.User.Query().
		Offset(offset).
		Limit(int(pageSize)).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	var users []*biz.User
	for _, po := range pos {
		users = append(users, &biz.User{
			ID:       uint64(po.ID),
			Name:     po.Name,
			Age:      po.Age,
			TenantID: po.TenantID,
		})
	}
	return users, total, nil
}
