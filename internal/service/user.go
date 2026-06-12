package service

import (
	"context"
	"smartbyteAcademy/domain"
	"smartbyteAcademy/dto"

	"github.com/google/uuid"
)

type UserService struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) domain.UserService {
	return &UserService{
		repo: repo,
	}
}

// Create implements [domain.UserService].
func (u *UserService) Create(ctx context.Context, user dto.CreateUser) error {
	// konversi dto.User ke domain.User
	data := domain.User{
		ID:       uuid.NewString(),
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	}
	return u.repo.Create(ctx, data)
}

// GetAll implements [domain.UserService].
func (u *UserService) GetAll(ctx context.Context) ([]dto.User, error) {
	user, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	var res []dto.User
	for _, v := range user {
		res = append(res, dto.User{
			Id:        v.ID,
			Name:      v.Name,
			Email:     v.Email,
			CreatedAt: v.CreatedAt.Time.Format("2006-01-02 15:04:05"),
		})
	}
	return res, nil
}
