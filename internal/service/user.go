package service

import (
	"context"
	"errors"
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

// Delete implements [domain.UserService].
func (u *UserService) Delete(ctx context.Context, id string) error {
	// check id
	cadangan, err := u.repo.GetById(ctx, id)
	if err != nil {
		return err
	}
	if cadangan.ID == "" {
		return errors.New("Data tidak ditemukan!")
	}
	return u.repo.Delete(ctx, id)
}

// GetById implements [domain.UserService].
func (u *UserService) GetById(ctx context.Context, id string) (user dto.User, err error) {
	dataset, err := u.repo.GetById(ctx, id)
	if err != nil {
		return dto.User{}, err
	}
	if dataset.ID == "" {
		return dto.User{}, errors.New("Data tidak ditemukan!")
	}
	return dto.User{
		Id:    dataset.ID,
		Name:  dataset.Name,
		Email: dataset.Email,
	}, nil
}

// Update implements [domain.UserService].
func (u *UserService) Update(ctx context.Context, user dto.UpdateUser) error {
	// check id
	cadangan, err := u.repo.GetById(ctx, user.Id)
	if err != nil {
		return err
	}
	if cadangan.ID == "" {
		return errors.New("Data tidak ditemukan!")
	}
	var data domain.User
	data.ID = user.Id
	data.Name = user.Name
	data.Email = user.Email
	return u.repo.Update(ctx, data)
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
			Id:    v.ID,
			Name:  v.Name,
			Email: v.Email,
			// CreatedAt: v.CreatedAt.Time.Format("2006-01-02 15:04:05"),
		})
	}
	return res, nil
}
